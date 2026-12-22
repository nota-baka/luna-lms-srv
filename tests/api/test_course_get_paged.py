from tests.helpers.factories import rand_client
from datetime import datetime
from httpx import Response
from tests.helpers.factories import add_crs_part
from tests.helpers.factories import make_crs
from tests.helpers.asserts import assert_error
from tests.helpers.factories import *
import httpx
import pytest

@pytest.mark.parametrize(
    "page_number,page_size", [
        (1, 15),
        (1, 10),
        (1, 5),
        (2, 10),
    ], ids=["page_limit_more_than_course_number", "page_limit_equals_course_number",
        "page_limit_less_than_course_number", "page_number_beyond_total_pages"],
)
def test_course_get_paged_success(make_crs, make_client_with_acc, add_crs_part, page_number: int, page_size: int):
    client, client_acc = make_client_with_acc()
    crss: list[dict] = []
    for i in range(10):
        crs = make_crs()
        add_crs_part(crs["id"], [client_acc["id"]])
        crss.append(crs)

    resp: Response = client.get(f"/api/v1/course/get/paged?page_number={page_number}&page_limit={page_size}")

    assert_error(resp, 200)

    body = resp.json()

    assert isinstance(body["courses"], list) and body["courses"]

    for crs in body["courses"]:
        assert isinstance(crs["id"], str) and crs["id"]
        assert isinstance(crs["title"], str) and crs["title"]
        assert isinstance(crs["description"], str) and crs["description"]
        assert isinstance(crs["keywords"], list) and crs["keywords"]
        assert isinstance(crs["starts_at"], str) and crs["starts_at"] and datetime.fromisoformat(crs["starts_at"])

        if crs["ends_at"] is not None:
            assert isinstance(crs["ends_at"], str) and datetime.fromisoformat(crs["ends_at"])

        if crs["managers"] is not None:
            assert isinstance(crs["managers"], list) and crs["managers"]

    assert isinstance(body["total_pages"], int) and body["total_pages"] and body["total_pages"] > 0 and body["total_pages"]
    assert isinstance(body["current_page"], int) and body["current_page"] and body["current_page"] > 0 and body["current_page"] <= body["total_pages"]

@pytest.mark.parametrize(
    "page_number,page_size,status", [
        (-10, 10, 400),
        (0, 10, 400),
        (1, -10, 400),
        (1, 0, 400),
    ], ids=["negative_page_number", "zero_page_number", "negative_page_limit", "zero_page_limit"]
)
def test_course_get_paged_failure(make_crs, make_client_with_acc, add_crs_part, page_number: int, page_size: int, status: int):
    client, client_acc = make_client_with_acc()
    crss: list[dict] = []
    for i in range(1):
        crs = make_crs()
        add_crs_part(crs["id"], [client_acc["id"]])
        crss.append(crs)

    resp: Response = client.get(f"/api/v1/course/get/paged?page_number={page_number}&page_limit={page_size}")

    assert_error(resp, status)
