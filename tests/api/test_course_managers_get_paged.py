from httpx._models import Response
from tests.helpers.factories import add_crs_mans
from tests.helpers.factories import make_crs
from tests.helpers.asserts import assert_error
from tests.helpers.factories import *
import httpx
import pytest

@pytest.mark.parametrize(
    'page_number,page_size,parts_num', [
        (1, 100, 10),
        (1, 10, 30),
        (1, 10, 25),
        (2, 10, 25),
        (5, 10, 25)
    ], ids=['one_page_less_than_limit', 'three_pages_whole', 'three_pages_remainder', 'start_from_second_page', 'beyond_total_pages_fix']
)
def test_course_managers_get_paged_success(admin_client: httpx.Client, make_crs, popul_mans, page_number: int, page_size: int, mans_num: int):
    crs = make_crs()
    parts: list[dict] = popul_mans(crs_id=crs['id'], mans_num=mans_num)

    resp: Response = admin_client.get(f'/api/v1/course/{crs['id']}/managers/get/paged?page_number={page_number}&page_limit={page_size}')

    assert_error(resp, 200)

    body = resp.json()

    assert isinstance(body['accounts'], list) and body['accounts']

    for acc in body['accounts']:
        assert isinstance(crs['id'], str) and crs['id']
        assert isinstance(crs['name'], str) and crs['name']
        assert isinstance(crs['email'], str) and crs['email']

    assert isinstance(body['total_pages'], int) and body['total_pages'] and body['total_pages'] > 0 and body['total_pages']
    assert isinstance(body['current_page'], int) and body['current_page'] and body['current_page'] > 0 and body['current_page'] <= body['total_pages']

@pytest.mark.parametrize(
    'crs_id,as_admin,page_number,page_size,status', [
        ('', False, 1, 10, 403),
        ('bad_id', True, 1, 10, 404),
        ('', True, -10, 10, 400),
        ('', True, 0, 10, 400),
        ('', True, 1, -10, 400),
        ('', True, 1, 0, 400),
    ], ids=['unauthorised_client', 'bad_course_id', 'negative_page_number', 'zero_page_number', 'negative_page_limit', 'zero_page_limit']
)
def test_course_managers_get_paged_success(admin_client: httpx.Client, rand_client: httpx.Client, make_crs, popul_mans, crs_id: str, as_admin: bool, page_number: int, page_size: int, status: int):
    if crs_id == '':
        crs = make_crs()
        crs_id = crs['id']
        popul_mans(crs_id=crs['id'], mans_num=1)

    client: httpx.Client
    if as_admin:
        client = admin_client
    else:
        client = rand_client

    resp: Response = client.get(f'/api/v1/course/{crs_id}/managers/get/paged?page_number={page_number}&page_limit={page_size}')

    assert_error(resp, status)
