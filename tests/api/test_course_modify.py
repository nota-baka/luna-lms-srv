from tests.helpers.factories import ZERO_TIME
from tests.helpers.factories import rel_isotime
from datetime import timedelta
from datetime import datetime
from zoneinfo import ZoneInfo
from tests.helpers.asserts import assert_error
from tests.helpers.factories import *
import httpx
import pytest

@pytest.mark.parametrize(
    'title,description,keywords,starts_at,ends_at', [
        (randw(), None, None, None, None),
        (None, randw(), None, None, None),
        (None, None, [randw(), randw()], None, None),
        (None, None, [], None, None),
        (randw(), randw(), None, None, None),
        (None, None, None, rel_isotime(5), None),
        (None, None, None, None, rel_isotime(14)),
        (None, None, None, None, ZERO_TIME),
        (None, None, None, rel_isotime(5), rel_isotime(14)),
        (randw(), randw(), [randw(), randw()], rel_isotime(5), rel_isotime(14)),
    ], ids=['title', 'description', 'keywords', 'empty_keywords', 'title-description',
    'starts-at', 'ends-at', 'null-ends-at', 'starts-at_ends-at', 'full'],
)
def test_course_modify_success(admin_client: httpx.Client, make_crs, title: str, description: str, keywords: list[str], starts_at: str, ends_at: str):
    crs_id = make_crs(starts_at=rel_isotime(2), ends_at=rel_isotime(10))["id"]
    json: dict = {
        'title': title,
        'description': description,
        'keywords': keywords,
        'starts_at': starts_at,
        'ends_at': ends_at,
    }

    resp = admin_client.patch(f'/api/v1/admin/course/{crs_id}/modify', json=json)

    assert_error(resp, 204)

@pytest.mark.parametrize(
    'starts_at,ends_at', [
        (rel_isotime(-1), None),
        (rel_isotime(11), None),
        (None, rel_isotime(4)),
        (rel_isotime(12), rel_isotime(11)),
    ], ids=['starts-at_low_oob', 'starts-at_high_oob', 'ends-at_low_oob',
    'new-starts-at_after_new-ends-at'],
)
def test_course_modify_failure(admin_client: httpx.Client, make_crs, starts_at: str, ends_at: str):
    crs_id = make_crs(starts_at=rel_isotime(5), ends_at=rel_isotime(10))["id"]
    json: dict = {
        'starts_at': starts_at,
        'ends_at': ends_at,
    }

    resp = admin_client.patch(f'/api/v1/admin/course/{crs_id}/modify', json=json)

    assert_error(resp, 400)
