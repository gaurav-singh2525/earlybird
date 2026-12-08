"""Guess the board slug a company uses on an ATS (blueprint §14.3, `probe_known_slugs`).

ATS job boards are addressed by a short slug, e.g. boards.greenhouse.io/<slug>.
We don't know a company's slug, so we generate likely candidates from its name
and website and let ValidateBoard (a real API call) confirm which one exists.
A wrong guess costs one HTTP request; a missed guess means the LLM-driven
careers-page search has to find the board instead.
"""

import re
from urllib.parse import urlsplit

# Two-label public suffixes where the company name sits one label further left
# (acme.co.in -> acme). Not exhaustive: a wrong guess is only a failed probe.
_TWO_LABEL_SUFFIXES = frozenset(
    {"co.in", "org.in", "net.in", "firm.in", "co.uk", "org.uk", "com.au", "com.sg", "co.jp"}
)

_NON_ALNUM = re.compile(r"[^a-z0-9]+")


def slug_candidates(name: str, website: str | None = None) -> list[str]:
    """Return candidate slugs in priority order, without duplicates.

    "Acme Labs", "https://www.acme.co.in" -> ["acmelabs", "acme-labs", "acme"]
    """
    words = _NON_ALNUM.sub(" ", name.lower()).split()
    candidates = ["".join(words), "-".join(words)]

    if website and (root := domain_root(website)):
        candidates.append(root)

    # dict.fromkeys keeps the first occurrence of each item, in order.
    return [c for c in dict.fromkeys(candidates) if c]


def domain_root(website: str) -> str | None:
    """Return the company label of a website: "https://jobs.acme.com/x" -> "acme"."""
    # urlsplit only finds the host when a scheme is present ("//" form).
    url = website.strip().lower()
    if "://" not in url:
        url = "https://" + url
    host = urlsplit(url).hostname
    if not host:
        return None

    labels = host.split(".")
    if len(labels) < 2:
        return None
    if ".".join(labels[-2:]) in _TWO_LABEL_SUFFIXES and len(labels) >= 3:
        return labels[-3]
    return labels[-2]
