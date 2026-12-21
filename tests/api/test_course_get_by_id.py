from datetime import timedelta
from datetime import datetime
from zoneinfo import ZoneInfo
from tests.helpers.asserts import assert_error
from tests.helpers.factories import *
import httpx
import pytest

# TODO: add check as course participant as well
def test_course_get_by_id_admin_success(admin_client: httpx.Client, make_crs):
    crs = make_crs()

    resp = admin_client.get(f"/api/v1/course/{crs["id"]}/get")

    assert_error(resp, 200)

    body = resp.json()
    assert isinstance(body["title"], str) and body["title"] and body["title"]  == crs["title"]
    assert isinstance(body["description"], str) and body["description"] and body["description"]  == crs["description"]
    assert isinstance(body["keywords"], list) and body["keywords"] and body["keywords"]  == crs["keywords"]

    assert isinstance(body["starts_at"], str) and body["starts_at"]
    actual_starts_at = datetime.fromisoformat(body["starts_at"])
    expected_starts_at = datetime.fromisoformat(crs["starts_at"])
    assert actual_starts_at == expected_starts_at

    if body["ends_at"] != None:
        assert isinstance(body["ends_at"], str) and body["ends_at"]
        actual_ends_at = datetime.fromisoformat(body["ends_at"])
        expected_ends_at = datetime.fromisoformat(crs["ends_at"])
        assert actual_ends_at == expected_ends_at

    assert isinstance(body["course_managers"], list) and body["course_managers"] and body["course_managers"]  == crs["course_managers"]

@pytest.mark.parametrize(
    "id,status", [
        ("bad_id", 403),
        (None, 403)
    ], ids=["bad_course_id", "not_allowed_course"]
)
def test_course_get_by_id_admin_failure(rand_client, make_crs, id: str, status: int):
    crs = make_crs()

    if id == None:
        id = crs["id"]

    resp = rand_client.get(f"/api/v1/course/{id}/get")

    assert_error(resp, status)
