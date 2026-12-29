"""Set up, update or reconnect the integration in Home Assistant."""

import probatio as vol

from homeassistant import config_entries
from homeassistant.const import CONF_TOKEN, CONF_URL
from homeassistant.core import callback
from homeassistant.helpers import selector
from homeassistant.helpers.aiohttp_client import async_get_clientsession

from . import make_client
from .api import (
    CertificateError, FeedError, InvalidKey, WeatherClient, WrongScope,
    normalize_url, parse_key,
)
from .const import (
    CONF_CA, CONF_INTERVAL, CONF_PRUNE, DEFAULT_INTERVAL, DEFAULT_URL, DOMAIN,
)


class RF433ConfigFlow(config_entries.ConfigFlow, domain=DOMAIN):
    """Offer the local service first. No network scans or management access."""

    VERSION = 1

    @staticmethod
    @callback
    def async_get_options_flow(config_entry):
        return RF433OptionsFlow()

    async def async_step_user(self, user_input=None):
        if user_input is None:
            try:
                local = WeatherClient(async_get_clientsession(self.hass), DEFAULT_URL, "")
                await local.check_server()
            except FeedError:
                return await self.async_step_server()
            return await self.async_step_local()
        return await self.async_step_server(user_input)

    async def async_step_local(self, user_input=None):
        if user_input and user_input.get("other_server"):
            return await self.async_step_server()
        return await self._form("local", user_input)

    async def async_step_server(self, user_input=None):
        return await self._form("server", user_input)

    async def async_step_reconfigure(self, user_input=None):
        return await self._form("reconfigure", user_input, self._get_reconfigure_entry())

    async def async_step_reauth(self, entry_data):
        return await self.async_step_reauth_confirm()

    async def async_step_reauth_confirm(self, user_input=None):
        return await self._form("reauth_confirm", user_input, self._get_reauth_entry())

    async def _form(self, step, user_input, entry=None):
        errors = {}
        original = dict(entry.data) if entry else {}
        url = original.get(CONF_URL, DEFAULT_URL)
        ca = original.get(CONF_CA, "")
        if user_input is not None:
            try:
                url = normalize_url(user_input.get(CONF_URL, url))
                ca = user_input.get(CONF_CA, ca).strip()
                if url.startswith("http:"):
                    ca = ""
                supplied = user_input.get(CONF_TOKEN, "").strip()
                if (step == "reconfigure" and url == original.get(CONF_URL)
                        and ca == original.get(CONF_CA, "") and not supplied):
                    key = original[CONF_TOKEN]
                else:
                    key = parse_key(supplied)
                if any(e.entry_id != getattr(entry, "entry_id", None)
                       and e.data.get(CONF_URL) == url for e in self._async_current_entries()):
                    return self.async_abort(reason="already_configured")
                data = {CONF_URL: url, CONF_TOKEN: key, CONF_CA: ca}
                client = await make_client(self.hass, data)
                await client.validate()
            except InvalidKey:
                errors[CONF_TOKEN] = "invalid_auth"
            except WrongScope:
                errors[CONF_TOKEN] = "wrong_scope"
            except CertificateError:
                errors["base"] = "certificate"
            except FeedError:
                errors["base"] = "cannot_connect"
            except ValueError:
                errors[CONF_URL] = "invalid_url"
            else:
                title = "RF433 Button Manager" if url == DEFAULT_URL else url.split("://")[1]
                if entry is not None:
                    return self.async_update_reload_and_abort(entry, title=title, data=data)
                return self.async_create_entry(title=title, data=data)

        form = {}
        remote = step in ("server", "reconfigure")
        if remote:
            form[vol.Required(CONF_URL, default=url)] = str
        required = vol.Optional if step in ("local", "reconfigure") else vol.Required
        form[required(vol.Secret(CONF_TOKEN))] = selector.TextSelector(
            selector.TextSelectorConfig(type=selector.TextSelectorType.PASSWORD)
        )
        if step == "local":
            form[vol.Optional("other_server", default=False)] = bool
        if remote:
            form[vol.Optional(CONF_CA, default=ca)] = selector.TextSelector(
                selector.TextSelectorConfig(multiline=True)
            )
        return self.async_show_form(step_id=step, data_schema=vol.Schema(form), errors=errors)


class RF433OptionsFlow(config_entries.OptionsFlowWithReload):
    async def async_step_init(self, user_input=None):
        if user_input is not None:
            return self.async_create_entry(title="", data={
                CONF_INTERVAL: int(user_input[CONF_INTERVAL]),
                CONF_PRUNE: user_input[CONF_PRUNE],
            })
        options = self.config_entry.options
        return self.async_show_form(step_id="init", data_schema=vol.Schema({
            vol.Required(CONF_INTERVAL, default=options.get(CONF_INTERVAL, DEFAULT_INTERVAL)):
                selector.NumberSelector(selector.NumberSelectorConfig(
                    min=10, max=300, step=1, mode=selector.NumberSelectorMode.BOX,
                    unit_of_measurement="s",
                )),
            vol.Required(CONF_PRUNE, default=options.get(CONF_PRUNE, True)): bool,
        }))
