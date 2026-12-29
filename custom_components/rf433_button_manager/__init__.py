"""GUI-only integration for the read-only RF433 weather interface."""

from datetime import timedelta
import logging

from homeassistant.const import CONF_TOKEN, CONF_URL, Platform
from homeassistant.exceptions import ConfigEntryAuthFailed, ConfigEntryNotReady
from homeassistant.helpers.aiohttp_client import async_get_clientsession
from homeassistant.helpers.update_coordinator import DataUpdateCoordinator, UpdateFailed

from .api import CertificateError, FeedError, InvalidKey, WeatherClient, certificate_context
from .const import CONF_CA, CONF_INTERVAL, DEFAULT_INTERVAL, DOMAIN

PLATFORMS = [Platform.SENSOR, Platform.BINARY_SENSOR]
_LOGGER = logging.getLogger(__name__)


async def make_client(hass, data):
    context = True
    if data.get(CONF_CA):
        context = await hass.async_add_executor_job(certificate_context, data[CONF_CA])
    return WeatherClient(
        async_get_clientsession(hass), data[CONF_URL], data[CONF_TOKEN], context
    )


async def async_setup_entry(hass, entry):
    try:
        client = await make_client(hass, entry.data)
    except CertificateError as err:
        raise ConfigEntryNotReady("Check the RF433 trust certificate") from err

    async def update():
        try:
            return await client.read()
        except InvalidKey as err:
            raise ConfigEntryAuthFailed("Replace the RF433 weather token") from err
        except CertificateError as err:
            raise UpdateFailed("Check the RF433 certificate in Reconfigure") from err
        except FeedError as err:
            raise UpdateFailed("RF433 weather service unavailable or invalid") from err

    coordinator = DataUpdateCoordinator(
        hass, _LOGGER, config_entry=entry, name=DOMAIN, update_method=update,
        update_interval=timedelta(seconds=entry.options.get(CONF_INTERVAL, DEFAULT_INTERVAL)),
    )
    await coordinator.async_config_entry_first_refresh()
    entry.runtime_data = coordinator
    await hass.config_entries.async_forward_entry_setups(entry, PLATFORMS)
    return True


async def async_unload_entry(hass, entry):
    return await hass.config_entries.async_unload_platforms(entry, PLATFORMS)
