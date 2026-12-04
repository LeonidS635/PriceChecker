from __future__ import annotations

from collections.abc import Awaitable, Callable
from typing import Protocol


class Consumer(Protocol):
    async def consume(self, callback: Callable[[bytes], Awaitable[None]]) -> None:
        """Process sequentially until an error; settle that delivery and return to the caller."""
        ...
