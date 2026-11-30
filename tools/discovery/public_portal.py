#!/usr/bin/env python3
"""Read-only, same-origin inventory of the public UJP entry page."""
import argparse
from html.parser import HTMLParser
import json
from urllib.error import HTTPError, URLError
from urllib.parse import urljoin, urlsplit
from urllib.request import HTTPRedirectHandler, Request, build_opener

SITES = {
    "ujp-etax": "https://etax-fl.ujp.gov.mk/",
    "ujp-eservices": "https://e-ujp.ujp.gov.mk/ureg/login.seam",
}
LIMIT = 1024 * 1024


def origin(url):
    parsed = urlsplit(url)
    if parsed.scheme != "https" or parsed.username is not None or parsed.port not in (None, 443):
        raise ValueError("unexpected redirect origin")
    return parsed.hostname


class SameOrigin(HTTPRedirectHandler):
    def redirect_request(self, request, fp, code, message, headers, destination):
        if origin(request.full_url) != origin(destination):
            raise ValueError("cross-origin redirect blocked")
        return super().redirect_request(request, fp, code, message, headers, destination)


class Assets(HTMLParser):
    def __init__(self, url):
        super().__init__()
        self.url = url
        self.refs = set()
        self.applet_tags = set()
        self.param_names = set()

    def handle_starttag(self, tag, attrs):
        values = dict(attrs)
        if tag in {"applet", "object", "embed"}:
            self.applet_tags.add(tag)
        if tag == "param" and values.get("name"):
            self.param_names.add(values["name"][:100])
        if tag in {"script", "applet", "object", "embed"}:
            for key in ("src", "archive", "data", "codebase"):
                if values.get(key):
                    for entry in values[key].split(","):
                        parsed = urlsplit(urljoin(self.url, entry.strip()))
                        if parsed.scheme == "https" and parsed.hostname:
                            self.refs.add((tag, parsed.hostname, parsed.path))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("portal", choices=SITES)
    args = parser.parse_args()
    url = SITES[args.portal]
    try:
        request = Request(url, headers={"User-Agent": "MKSign-Public-Compatibility-Probe/0.1"})
        with build_opener(SameOrigin()).open(request, timeout=15) as response:
            data = response.read(LIMIT + 1)
            if len(data) > LIMIT or response.headers.get_content_type() not in ("text/html", "application/xhtml+xml"):
                raise ValueError("unexpected HTML content type or size")
            page = Assets(response.url)
            page.feed(data.decode(response.headers.get_content_charset() or "utf-8", errors="replace"))
            print(json.dumps({"portal": args.portal, "http": response.status,
                              "asset_paths": sorted(page.refs), "applet_tags": sorted(page.applet_tags),
                              "param_names": sorted(page.param_names), "scope": "PUBLIC_GET_ONLY"}, indent=2))
    except (HTTPError, URLError, OSError, ValueError) as error:
        print(json.dumps({"portal": args.portal, "status": "PUBLIC_PROBE_BLOCKED", "reason": str(error)}))
        return 17
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
