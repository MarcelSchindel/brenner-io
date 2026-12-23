"""Client for the Brenner:IO web interface. The key is read-only."""

from __future__ import annotations

from typing import Any

import aiohttp
from yarl import URL


class BrennerError(Exception):
    """Unreachable or unexpected response."""


class BrennerAuthError(BrennerError):
    """The access key is wrong."""


def base_url(user_text: str) -> str:
    """Turn 192.168.1.5:8080 or a copied address into the base URL."""
    text = user_text.strip()
    if "://" not in text:
        text = f"http://{text}"
    try:
        url = URL(text)
        if url.scheme not in ("http", "https") or not url.host:
            raise ValueError
        # Without a port, the one of the web interface is meant
        if url.scheme == "http" and url.explicit_port is None:
            url = url.with_port(8080)
        return str(url.origin())
    except ValueError as err:
        raise BrennerError("Invalid address") from err


class BrennerClient:
    """Read values and history."""

    def __init__(self, session: aiohttp.ClientSession, address: str, key: str) -> None:
        self.address = address
        self._session = session
        self._headers = {"Authorization": f"Bearer {key}"}

    async def fetch(self, path: str, **params: Any) -> Any:
        """Request a path below /api."""
        try:
            async with self._session.get(
                f"{self.address}/api/{path}",
                params=params,
                headers=self._headers,
                timeout=aiohttp.ClientTimeout(total=10),
                allow_redirects=False,
            ) as response:
                if response.status in (401, 403):
                    raise BrennerAuthError("The access key is wrong")
                if response.status != 200:
                    raise BrennerError(f"Brenner:IO answered with error {response.status}")
                return await response.json()
        except (aiohttp.ClientError, TimeoutError, ValueError) as err:
            raise BrennerError(f"Brenner:IO cannot be reached at {self.address}") from err

    async def state(self) -> dict[str, Any]:
        """All current values."""
        data = await self.fetch("ha")
        if not isinstance(data, dict) or "id" not in data or "values" not in data:
            raise BrennerError("No Brenner:IO at this address")
        return data
