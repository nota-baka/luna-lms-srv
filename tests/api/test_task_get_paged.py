from httpx import Response
from tests.helpers.asserts import assert_error
from tests.helpers.factories import *
import httpx
import pytest

# @pytest.mark.parametrize(
#     "client_role,page_number,page_size", [
#         ("student", 1, 10),
#         ("course_manager", 1, 30),
#         ("course_manager", 1, 20),
#         ("course_manager", 1, 10),
#         ("course_manager", 5, 10),
#     ], ids=["as_student",
#         "page_limit_more_than_course_number", "page_limit_equals_course_number",
#         "page_limit_less_than_course_number", "page_number_beyond_total_pages"],
# )
# def test_task_get_paged_success(make_client_with_acc, make_crs, add_crs_part, popul_tasks, client_role: str, page_number: int, page_size: int):
#     client, client_acc = make_client_with_acc(role=client_role)

#     crs: dict
#     if client_role == 'student':
#         crs = make_crs()
#         add_crs_part(crs_id=crs["id"], parts_ids=[client_acc["id"]])
#     else:
#         crs = make_crs(managers=[client_acc["id"]])

#     VIS_TASKS_NUM=10
#     INVIS_TASKS_NUM=10
#     popul_tasks(crs["id"], tasks_num=VIS_TASKS_NUM, visible=False)
#     popul_tasks(crs["id"], tasks_num=INVIS_TASKS_NUM, visible=True)

#     resp: Response = client.get(f"/api/v1/course/{crs["id"]}/task/get/paged?page_number={page_number}&page_limit={page_size}")

#     assert_error(resp, 200)

#     body = resp.json()

#     assert isinstance(body["tasks"], list)
#     assert isinstance(body["total_pages"], int) and body["total_pages"] and body["total_pages"] > 0
#     assert isinstance(body["current_page"], int) and body["current_page"] > 0 and body["current_page"] <= body["total_pages"]

#     for task in body["tasks"]:
#         assert isinstance(task["id"], str)
#         assert isinstance(task["title"], str)
#         assert isinstance(task["starts_at"], str) and datetime.fromisoformat(task["starts_at"])

#         if task["ends_at"] is not None:
#             assert isinstance(task["ends_at"], str) and datetime.fromisoformat(task["ends_at"])

#         if task["max_session_time"] is not None:
#             assert isinstance(task["max_session_time"], int) and task["max_session_time"] >= 0

# @pytest.mark.parametrize(
#     "as_rand_client,page_number,page_size,status", [
#         (True, 1, 10, 403),
#         (False, -10, 10, 400),
#         (False, 0, 10, 400),
#         (False, 1, -10, 400),
#         (False, 1, 0, 400),
#     ], ids=["as_non_participant", "negative_page_number", "zero_page_number", "negative_page_limit", "zero_page_limit"]
# )
# def test_task_get_paged_success(make_client_with_acc, make_crs, add_crs_part, popul_tasks, rand_client, as_rand_client: bool, page_number: int, page_size: int, status: int):
#     client: httpx.Client

#     crs = make_crs()
#     if as_rand_client:
#         client = rand_client
#     else:
#         client, client_acc = make_client_with_acc(role='student')
#         add_crs_part(crs_id=crs["id"], parts_ids=[client_acc["id"]])

#     VIS_TASKS_NUM=10
#     INVIS_TASKS_NUM=10
#     popul_tasks(crs["id"], tasks_num=VIS_TASKS_NUM, visible=False)
#     popul_tasks(crs["id"], tasks_num=INVIS_TASKS_NUM, visible=True)

#     resp: Response = client.get(f"/api/v1/course/{crs["id"]}/task/get/paged?page_number={page_number}&page_limit={page_size}")

#     assert_error(resp, status)
