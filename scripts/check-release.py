"""Keep one version and one documented download across both components."""
import json
from pathlib import Path
import re
import subprocess

root = Path(__file__).resolve().parents[1]
component = root / "custom_components/rf433_button_manager"


def check(ok, message):
    if not ok:
        raise SystemExit(message)


version = re.search(r'^const Version = "([^"]+)"$', (root / "internal/app/engine.go").read_text(), re.M)[1]
manifest = json.loads((component / "manifest.json").read_text())
check(manifest["version"] == version, "Linux and Home Assistant versions differ")
check(manifest["domain"] == component.name and manifest["config_flow"], "Check the integration domain and UI setup")
check(json.loads((root / "hacs.json").read_text())["name"] == manifest["name"], "Check the HACS name")
check(json.loads((component / "strings.json").read_text()) ==
      json.loads((component / "translations/en.json").read_text()), "English translation is out of sync")
if re.fullmatch(r"\d+\.\d+\.\d+", version):
    check(manifest["documentation"].endswith(f"/blob/v{version}/docs/HOME_ASSISTANT.md"), "Check the guide URL")
    package = f"rf433-button-manager-{version}-linux-amd64.zip"
    for doc in ("README.md", "docs/GETTING-STARTED.md", "docs/UPGRADING.md"):
        text = (root / doc).read_text()
        check(package + ".sha256" in text and f"/v{version}" in text, f"Update download instructions in {doc}")
    for path in ("docs/HOME_ASSISTANT.md", "internal/webui/static/index.html", "CHANGELOG.md"):
        check(f"v{version}" in (root / path).read_text(), f"Update {path} for v{version}")
for doc in ("README.md", "AGENTS.md", "HANDOFF.md", "CHANGELOG.md", "docs/GETTING-STARTED.md",
            "docs/UPGRADING.md", "docs/HOME_ASSISTANT.md", "docs/SENSORS.md"):
    path = root / doc
    text = path.read_text()
    for target in re.findall(r'\]\(([^ )]+)\)', text):
        rel = target.split("#")[0]
        if rel and "://" not in rel:
            check((path.parent / rel).is_file(), f"Missing file in {doc}: {target}")
    for block in re.findall(r'^```(?:bash|sh)\n(.*?)^```', text, re.M | re.S):
        subprocess.run(["bash", "-n"], input=block, text=True, check=True)
print(f"Linux + HACS {version}: version, links and shell syntax checked")
