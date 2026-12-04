from __future__ import annotations

import asyncio
import logging
import signal

from extractor.config import Settings
from extractor.consumer.nats import NATSConsumer
from extractor.worker import JobWorker

logger = logging.getLogger(__name__)


def main() -> None:
    logging.basicConfig(
        level=logging.INFO,
        format="%(asctime)s %(levelname)s %(name)s %(message)s",
    )

    asyncio.run(run(Settings.from_env()))


async def run(settings: Settings) -> None:
    worker = JobWorker(settings.job_timeout_seconds)
    consumer = NATSConsumer(settings)
    loop = asyncio.get_running_loop()
    task = asyncio.current_task()
    assert task is not None
    for sig in (signal.SIGINT, signal.SIGTERM):
        loop.add_signal_handler(sig, task.cancel)

    try:
        while True:
            await worker.start()
            await consumer.consume(worker.process)
    except asyncio.CancelledError:
        logger.info("Extractor stopping")
    finally:
        await worker.close()
        for sig in (signal.SIGINT, signal.SIGTERM):
            loop.remove_signal_handler(sig)


if __name__ == "__main__":
    main()
