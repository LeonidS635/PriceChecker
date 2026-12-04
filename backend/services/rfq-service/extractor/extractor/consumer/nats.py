from __future__ import annotations

import json
import logging
from collections.abc import Awaitable, Callable
from dataclasses import replace

import nats
import nats.js.api
import nats.js.errors

from extractor.config import Settings
from extractor.worker import JobTimeoutError

logger = logging.getLogger(__name__)


class NATSConsumer:
    def __init__(self, settings: Settings) -> None:
        self._url = settings.nats_url
        self._stream = settings.nats_consumer_stream
        self._subject = settings.nats_consumer_subject
        self._durable = settings.nats_consumer_durable
        self._max_deliver = settings.nats_consumer_max_deliver
        self._ack_wait = settings.nats_consumer_ack_wait_seconds

    async def consume(self, callback: Callable[[bytes], Awaitable[None]]) -> None:
        nc = await nats.connect(self._url)
        sub = None
        try:
            js = nc.jetstream()
            await self._ensure_stream(js)
            consumer_config = await self._consumer_config(js)
            sub = await js.subscribe(
                self._subject,
                stream=self._stream,
                durable=self._durable,
                config=consumer_config,
                manual_ack=True,
            )
            logger.info(
                "Subscribed to NATS subject %r (stream=%r, durable=%r, ack_wait=%ss, max_deliver=%s)",
                self._subject,
                self._stream,
                self._durable,
                self._ack_wait,
                self._max_deliver,
            )
            async for msg in sub.messages:
                try:
                    await callback(msg.data)
                except Exception as exc:
                    if isinstance(exc, JobTimeoutError):
                        terminate = True
                        try:
                            job_id = json.loads(msg.data).get("job_id", "unknown")
                        except (ValueError, AttributeError):
                            job_id = "unknown"
                        logger.error("Job %s timed out: %s; worker stopped, terminating delivery", job_id, exc)
                    else:
                        num_delivered = msg.metadata.num_delivered if msg.metadata else 1
                        terminate = num_delivered >= self._max_deliver
                        if terminate:
                            logger.exception(
                                "Failed to process message after %d delivery attempt(s), giving up",
                                num_delivered,
                            )
                        else:
                            logger.exception(
                                "Failed to process message (attempt %d/%d), nacking",
                                num_delivered,
                                self._max_deliver,
                            )

                    # Stop deliveries before TERM/NAK frees the next message.
                    # The caller can then prepare the worker without consuming AckWait.
                    await sub.unsubscribe()
                    sub = None
                    await nc.flush()
                    if terminate:
                        await msg.term()
                    else:
                        await msg.nak()
                    return
                await msg.ack()
        finally:
            if sub is not None:
                await sub.unsubscribe()
            await nc.drain()
            logger.info("NATS consumer stopped")

    async def _consumer_config(self, js: nats.js.JetStreamContext) -> nats.js.api.ConsumerConfig:
        try:
            info = await js.consumer_info(self._stream, self._durable)
        except nats.js.errors.NotFoundError:
            return nats.js.api.ConsumerConfig(
                ack_wait=self._ack_wait,
                max_deliver=self._max_deliver,
                max_ack_pending=1,
            )

        # Binding an existing durable does not apply the config passed to subscribe.
        config = replace(
            info.config,
            ack_wait=self._ack_wait,
            max_deliver=self._max_deliver,
            max_ack_pending=1,
            backoff=None,
        )
        await js.add_consumer(self._stream, config=config)
        return config

    async def _ensure_stream(self, js: nats.js.JetStreamContext) -> None:
        try:
            self._stream = await js.find_stream_name_by_subject(self._subject)
        except nats.js.errors.NotFoundError:
            await js.add_stream(name=self._stream, subjects=[self._subject])
            logger.info("Created NATS JetStream stream %r", self._stream)
