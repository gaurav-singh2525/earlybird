import pytest

from onboard.slugs import domain_root, slug_candidates


@pytest.mark.parametrize(
    ("name", "website", "expected"),
    [
        ("Acme Labs", "https://www.acme.co.in", ["acmelabs", "acme-labs", "acme"]),
        ("Razorpay", "razorpay.com", ["razorpay"]),  # all three forms collapse to one
        ("Zeta (Directi)", None, ["zetadirecti", "zeta-directi"]),  # punctuation dropped
        ("  CRED  ", "https://cred.club/careers", ["cred"]),  # whitespace + path ignored
        ("!!!", None, []),  # nothing usable: no empty-string slugs
    ],
)
def test_slug_candidates(name: str, website: str | None, expected: list[str]) -> None:
    assert slug_candidates(name, website) == expected


@pytest.mark.parametrize(
    ("website", "expected"),
    [
        ("https://jobs.acme.com/open-roles", "acme"),  # subdomain skipped
        ("acme.co.in", "acme"),  # two-label suffix, no scheme
        ("https://www.acme.co.uk", "acme"),
        ("http://localhost", None),  # single label: no company name
        ("", None),
    ],
)
def test_domain_root(website: str, expected: str | None) -> None:
    assert domain_root(website) == expected
