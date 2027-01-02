from tests.helpers.factories import rel_isotime
from datetime import timedelta
from datetime import datetime
from zoneinfo import ZoneInfo
from tests.helpers.asserts import assert_error
from tests.helpers.factories import *
import httpx
import pytest

# @pytest.mark.parametrize(
#     "visible,ends_at,max_session_time", [
#         (False, None, None),
#         (True, rel_isotime(days=20), None),
#         (True, None, 60*60),
#         (True, rel_isotime(days=20), 60*60),
#     ], ids=["not_visible", "ends_at", "max_session_time", "ends_at_and_max_session"],
# )
# def test_task_add_success(make_client_with_acc, make_crs, visible: bool, ends_at: datetime, max_session_time: int):
#     task = {
#         "title": randw(),
#         "visible": visible,
#         "starts_at": rel_isotime(days=10)
#     }

#     if ends_at is not None:
#         task["ends_at"] = ends_at

#     if max_session_time is not None:
#         task["max_session_time"] = max_session_time

#     client: httpx.Client

#     client, acc = make_client_with_acc(role="course_manager")
#     crs = make_crs(managers=[acc["id"]])

#     resp = client.put(f'/api/v1/course/{crs["id"]}/task/add', json=task)

#     assert_error(resp, 200)

#     body = resp.json()
#     assert isinstance(body["task_id"], str) and body["task_id"]

# @pytest.mark.parametrize(
#     "crs_starts_at,crs_ends_at,title,task_starts_at,task_ends_at,max_session_time,status", [
#         (rel_isotime(8), rel_isotime(16), "", rel_isotime(9), rel_isotime(15), 0, 400),
#         (rel_isotime(8), rel_isotime(16), "Title", rel_isotime(7), rel_isotime(15), 0, 400),
#         (rel_isotime(8), rel_isotime(16), "Title", rel_isotime(17), rel_isotime(25), 0, 400),
#         (rel_isotime(8), rel_isotime(16), "Title", rel_isotime(9), rel_isotime(18), 0, 400),
#         (rel_isotime(8), rel_isotime(16), "Title", rel_isotime(14), rel_isotime(15), 60*60*24*10, 400),
#     ], ids=["no_title", "task_starts_before_course_starts", "task_starts_after_course_ends", "task_ends_after_course_ends", "task_session_ends_after_task_ends"],
# )
# def test_task_add_failure(make_client_with_acc, make_crs, crs_starts_at: datetime, crs_ends_at: datetime, title: str, task_starts_at: datetime, task_ends_at: datetime, max_session_time: int, status: int):
#     task = {
#         "title": title,
#         "visible": True,
#         "starts_at": task_starts_at,
#         "ends_at": task_ends_at,
#         "max_session_time": max_session_time,
#     }

#     client, acc = make_client_with_acc(role="course_manager")
#     crs = make_crs(starts_at=crs_starts_at, ends_at=crs_ends_at, managers=[acc["id"]])

#     resp = client.put(f'/api/v1/course/{crs["id"]}/task/add', json=task)

#     assert_error(resp, status)
