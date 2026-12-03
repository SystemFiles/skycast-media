import json
import os
import urllib.request

PUSHOVER_APP_TOKEN = os.environ["PUSHOVER_APP_TOKEN"]
PUSHOVER_USER_KEY = os.environ["PUSHOVER_USER_KEY"]

with open("/config/notifications.json") as f:
    config = json.load(f)


def call(method, url, api_key, body=None):
    request = urllib.request.Request(
        url,
        method=method,
        headers={"X-Api-Key": api_key, "Content-Type": "application/json"},
        data=None if body is None else json.dumps(body).encode(),
    )
    with urllib.request.urlopen(request, timeout=30) as response:
        return json.load(response)


for app in ("sonarr", "radarr"):
    api_key = os.environ[f"{app.upper()}__AUTH__APIKEY"]
    url = f"{config[app]['url']}/api/v3/notification"
    notification = config[app]["notification"]
    notification["fields"] += [
        {"name": "apiKey", "value": PUSHOVER_APP_TOKEN},
        {"name": "userKey", "value": PUSHOVER_USER_KEY},
    ]
    existing = next((n for n in call("GET", url, api_key) if n["name"] == notification["name"]), None)
    # The apps send a test message when saving an enabled notification, unless an update sets forceSave.
    # Creating it with no events keeps it disabled.
    if existing is None:
        existing = call("POST", url, api_key, {k: v for k, v in notification.items() if not k.startswith("on")})
    call("PUT", f"{url}/{existing['id']}?forceSave=true", api_key, {**notification, "id": existing["id"]})
    print(f"{app}: saved {notification['name']}")

# Seerr's "types" is a bitmask: pending 2, approved 4, available 8, failed 16.
seerr = config["seerr"]
seerr["pushover"]["options"] |= {"accessToken": PUSHOVER_APP_TOKEN, "userToken": PUSHOVER_USER_KEY}
call("POST", f"{seerr['url']}/api/v1/settings/notifications/pushover", os.environ["SEERR_API_KEY"], seerr["pushover"])
print("seerr: saved Pushover")
