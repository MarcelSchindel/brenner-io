"""Setup through the Home Assistant interface."""

from __future__ import annotations

from collections.abc import Mapping
from typing import Any

import voluptuous as vol

from homeassistant.config_entries import ConfigFlow, ConfigFlowResult
from homeassistant.const import CONF_TOKEN, CONF_URL
from homeassistant.helpers.aiohttp_client import async_get_clientsession
from homeassistant.helpers.selector import TextSelector, TextSelectorConfig, TextSelectorType

from .api import BrennerClient, BrennerError, BrennerAuthError, base_url
from .const import DOMAIN

SECRET = TextSelector(TextSelectorConfig(type=TextSelectorType.PASSWORD))


class BrennerConfigFlow(ConfigFlow, domain=DOMAIN):
    """Ask for address and access key."""

    VERSION = 1

    async def _validate(self, user_text: dict[str, Any], errors: dict[str, str]) -> tuple[str, dict[str, Any]] | None:
        try:
            url = base_url(user_text[CONF_URL])
        except BrennerError:
            errors[CONF_URL] = "address"
            return None
        try:
            state = await BrennerClient(async_get_clientsession(self.hass), url, user_text[CONF_TOKEN].strip()).state()
        except BrennerAuthError:
            errors[CONF_TOKEN] = "token"
        except BrennerError:
            errors["base"] = "connection"
        else:
            if state["mode"]:
                return url, state
            errors["base"] = "not_set_up"
        return None

    async def async_step_user(self, user_input: dict[str, Any] | None = None) -> ConfigFlowResult:
        """Initial setup."""
        errors: dict[str, str] = {}
        if user_input and (valid := await self._validate(user_input, errors)):
            url, state = valid
            is_demo = state["mode"] == "demo"
            await self.async_set_unique_id(state["id"] + ("_demo" if is_demo else ""))
            data = {CONF_URL: url, CONF_TOKEN: user_input[CONF_TOKEN].strip(), "demo": is_demo}
            self._abort_if_unique_id_configured(updates=data)
            return self.async_create_entry(title="Brenner:IO Demo" if is_demo else "Brenner:IO", data=data)
        return self.async_show_form(
            step_id="user",
            data_schema=self.add_suggested_values_to_schema(
                vol.Schema({vol.Required(CONF_URL): str, vol.Required(CONF_TOKEN): SECRET}),
                {CONF_URL: user_input[CONF_URL]} if user_input else {},
            ),
            errors=errors,
        )

    async def async_step_reconfigure(self, user_input: dict[str, Any] | None = None) -> ConfigFlowResult:
        """New address or new key."""
        entry, errors = self._get_reconfigure_entry(), {}
        if user_input:
            user_input.setdefault(CONF_TOKEN, entry.data[CONF_TOKEN])
            if valid := await self._validate(user_input, errors):
                await self.async_set_unique_id(valid[1]["id"] + ("_demo" if valid[1]["mode"] == "demo" else ""))
                self._abort_if_unique_id_mismatch(reason="different_device")
                return self.async_update_reload_and_abort(
                    entry, data_updates={CONF_URL: valid[0], CONF_TOKEN: user_input[CONF_TOKEN].strip()}
                )
        return self.async_show_form(
            step_id="reconfigure",
            data_schema=self.add_suggested_values_to_schema(
                vol.Schema({vol.Required(CONF_URL): str, vol.Optional(CONF_TOKEN): SECRET}),
                {CONF_URL: (user_input or entry.data)[CONF_URL]},
            ),
            errors=errors,
        )

    async def async_step_reauth(self, entry_data: Mapping[str, Any]) -> ConfigFlowResult:
        """The key was renewed in Brenner:IO."""
        return await self.async_step_reauth_confirm()

    async def async_step_reauth_confirm(self, user_input: dict[str, Any] | None = None) -> ConfigFlowResult:
        """Ask for the new key."""
        entry, errors = self._get_reauth_entry(), {}
        if user_input and await self._validate({CONF_URL: entry.data[CONF_URL], **user_input}, errors):
            return self.async_update_reload_and_abort(entry, data_updates={CONF_TOKEN: user_input[CONF_TOKEN].strip()})
        return self.async_show_form(
            step_id="reauth_confirm", data_schema=vol.Schema({vol.Required(CONF_TOKEN): SECRET}), errors=errors
        )
