from tests.helpers.factories import rel_isotime
from datetime import timedelta
from datetime import datetime
from zoneinfo import ZoneInfo
from tests.helpers.asserts import assert_error
from tests.helpers.factories import *
import httpx
import pytest

@pytest.mark.parametrize(
    "visible,ends_at,max_session_time,as_manager", [
        (True, None, None, True),
        (False, None, None, False),
        (True, rel_isotime(days=20), None, False),
        (True, None, 60*60, False),
        (True, rel_isotime(days=20), 60*60, False),
    ], ids=["as_course_manager", "not_visible", "ends_at", "max_session_time", "ends_at_and_max_session"],
)
def test_task_add_success(admin_client: httpx.Client, make_client_with_acc, make_crs, visible: bool, ends_at: datetime, max_session_time: int, as_manager: bool):
    task = {
        "title": randw(),
        "visible": visible,
        "starts_at": rel_isotime(days=10)
    }

    if ends_at is not None:
        task["ends_at"] = ends_at

    if max_session_time is not None:
        task["max_session_time"] = max_session_time

    client: httpx.Client

    crs: dict

    if as_manager:
        client, acc = make_client_with_acc(role="course_manager")
        crs = make_crs(managers=[acc["id"]])
    else:
        client = admin_client
        crs = make_crs()

    resp = client.put(f'/api/v1/course/{crs["id"]}/task/add', json=task)

    assert_error(resp, 200)

    body = resp.json()
    assert isinstance(body["task_id"], str) and body["task_id"]
