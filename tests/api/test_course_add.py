from datetime import timedelta
from datetime import datetime
from zoneinfo import ZoneInfo
from tests.helpers.asserts import assert_error
from tests.helpers.factories import *
import httpx
import pytest

@pytest.mark.parametrize(
    'title,description,keywords,starts_at,ends_at', [
        (randw(), randw(), [randw(), randw()], datetime.now(tz=ZoneInfo('Asia/Singapore')) + timedelta(days=1), None),
        (randw(), randw(), [randw(), randw()], datetime.now(tz=ZoneInfo('Asia/Singapore')) + timedelta(days=1), datetime.now(tz=ZoneInfo('Asia/Singapore')) + timedelta(days=5)),
    ], ids=['no_ends-at', 'full_set']
)
def test_course_add_success(admin_client: httpx.Client, title: str, description: str, keywords: set[str], starts_at: datetime, ends_at: datetime):
    crs = {
        'title': title,
        'description': description,
        'starts_at': starts_at.isoformat()
    }

    if len(keywords) != 0:
        crs['keywords'] = keywords

    if ends_at != None:
        crs['ends_at'] = ends_at.isoformat()

    resp = admin_client.put('/api/v1/admin/course/add', json=crs)

    assert_error(resp, 200)

    body = resp.json()
    assert isinstance(body['course_id'], str) and body['course_id']

@pytest.mark.parametrize(
    'title,description,keywords,starts_at,ends_at,status', [
        ('', randw(), [randw(), randw()], datetime.now(tz=ZoneInfo('Asia/Singapore')) + timedelta(days=1), None, 400),
        (randw(), '', [randw(), randw()], datetime.now(tz=ZoneInfo('Asia/Singapore')) + timedelta(days=1), None, 400),
        (randw(), randw(), [], datetime.now(tz=ZoneInfo('Asia/Singapore')) + timedelta(days=1), None, 400),
        (randw(), randw(), [randw(), randw()], None, None, 400),
        (randw(), randw(), [randw(), randw()], datetime.now() + timedelta(days=1), None, 400),
        (randw(), randw(), [randw(), randw()], datetime.now(tz=ZoneInfo('Asia/Singapore')) - timedelta(days=1), None, 400),
        (randw(), randw(), [randw(), randw()], datetime.now(tz=ZoneInfo('Asia/Singapore')) + timedelta(days=2), datetime.now(tz=ZoneInfo('Asia/Singapore')) + timedelta(days=1), 400),
    ], ids=['no_title', 'no_description', 'no_keywords', 'no_starts_at', 'no_starts_at_timezone', 'wrong_starts_at', 'ends_at_before_starts_at']
)
def test_course_add_failure(admin_client: httpx.Client, title: str, description: str, keywords: set[str], starts_at: datetime, ends_at: datetime, status: int):
    crs = {
        'title': title,
        'description': description,
    }

    if len(keywords) != 0:
        crs['keywords'] = keywords

    if starts_at != None:
        crs['starts_at'] = starts_at.isoformat()

    if ends_at != None:
        crs['ends_at'] = ends_at.isoformat()

    resp = admin_client.put('/api/v1/admin/course/add', json=crs)

    assert_error(resp, status)
