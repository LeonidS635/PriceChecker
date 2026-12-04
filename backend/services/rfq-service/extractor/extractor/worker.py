from __future__ import annotations

import asyncio
import base64
import json
import logging
import os
import signal
import sys

logger = logging.getLogger(__name__)


class JobTimeoutError(TimeoutError):
    """The job exceeded its deadline and its worker was killed."""


class JobWorker:
    """Run jobs sequentially in a reusable process with a hard per-job deadline."""

    def __init__(self, timeout_seconds: float) -> None:
        self._timeout_seconds = timeout_seconds
        self._process: asyncio.subprocess.Process | None = None

    async def process(self, body: bytes) -> None:
        try:
            async with asyncio.timeout(self._timeout_seconds):
                assert self._process is not None and self._process.stdin is not None
                self._process.stdin.write(base64.b64encode(body) + b"\n")
                await self._process.stdin.drain()
                response = await self._read_response()
        except TimeoutError as exc:
            await self.close()
            raise JobTimeoutError(f"processing exceeded {self._timeout_seconds:g} seconds") from exc
        except BaseException:
            await self.close()
            raise

        if not response.get("ok"):
            raise RuntimeError(response.get("error", "Extraction worker failed"))

    async def start(self) -> None:
        """Prepare the worker before subscribing to jobs; reuse it while it is alive."""
        if self._process is not None:
            return

        self._process = await asyncio.create_subprocess_exec(
            sys.executable,
            "-m",
            "extractor.worker",
            stdin=asyncio.subprocess.PIPE,
            stdout=asyncio.subprocess.PIPE,
            start_new_session=True,
        )
        response = await self._read_response()
        if not response.get("ready"):
            raise RuntimeError("Extraction worker did not initialize")

    async def _read_response(self) -> dict:
        assert self._process is not None and self._process.stdout is not None
        line = await self._process.stdout.readline()
        if not line:
            raise RuntimeError("Extraction worker exited before returning a result")
        return json.loads(line)

    async def close(self) -> None:
        process, self._process = self._process, None
        if process is None:
            return
        # Also stop converters launched by the worker, such as LibreOffice.
        try:
            os.killpg(process.pid, signal.SIGKILL)
        except ProcessLookupError:
            pass
        await process.wait()


def main() -> None:
    # Reserve a separate descriptor for replies: libraries may print to stdout.
    replies = os.fdopen(os.dup(sys.stdout.fileno()), "w", encoding="utf-8")
    os.dup2(sys.stderr.fileno(), sys.stdout.fileno())
    sys.stdout = sys.stderr
    logging.basicConfig(
        level=logging.INFO,
        format="%(asctime)s %(levelname)s %(name)s %(message)s",
    )

    from extractor.anonymizer.gliner import GLiNERAnonymizer
    from extractor.config import Settings
    from extractor.llm.openai import OpenAILLMClient
    from extractor.pipeline import process_message
    from extractor.publisher.nats import NATSPublisher
    from extractor.storage.s3 import S3Storage

    settings = Settings.from_env()
    storage = S3Storage(settings)
    llm = OpenAILLMClient(settings)
    publisher = NATSPublisher(settings)
    anonymizer = GLiNERAnonymizer(device=settings.gliner_device)
    anonymizer.warmup()
    replies.write('{"ready":true}\n')
    replies.flush()

    for line in sys.stdin.buffer:
        try:
            process_message(base64.b64decode(line), storage, llm, anonymizer, publisher)
        except Exception as exc:
            logger.exception("Job processing failed")
            response = {"error": f"{type(exc).__name__}: {exc}"[:1000]}
        else:
            response = {"ok": True}
        replies.write(json.dumps(response) + "\n")
        replies.flush()


if __name__ == "__main__":
    main()
