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
    'order_by,order_desc,filter_by,filter_value', [
        ('id', False, '', ''),
        ('role', False, '', ''),
        ('name', False, '', ''),
        ('email', False, '', ''),
        ('id', True, '', ''),
        ('id', False, 'role', 'student'),
        ('id', False, 'name', 'lic'),
        ('id', False, 'email', 'alice'),
    ], ids=[
        'order_by_id', 'order_by_role', 'order_by_name', 'order_by_email', 'order_desc',
        'filter_by_role', 'filter_by_name', 'filter_by_email',
    ]
)
def test_account_get_paged_success(admin_client: httpx.Client, make_acc, order_by: str, order_desc: bool, filter_by: str, filter_value: str):
    for i in range(10):
        make_acc(role='student')

    queryParams: list[str] = []
    if order_by != '':
        queryParams.append(f'order_by={order_by}')
    if order_desc:
        queryParams.append(f'order_desc=true')
    if filter_by != '':
        queryParams.append(f'filter_by={filter_by}')
    if filter_value != '':
        queryParams.append(f'filter_value={filter_value}')

    query = '&'.join(queryParams)

    resp: Response = admin_client.get(f'/api/v1/admin/account/get/paged?{query}')

    assert_error(resp, 200)

    body = resp.json()

    assert isinstance(body['accounts'], list)

    for acc in body['accounts']:
        assert isinstance(acc['id'], str)
        assert isinstance(acc['role'], str)
        assert isinstance(acc['name'], str)
        assert isinstance(acc['email'], str)
        assert isinstance(acc['is_deleted'], bool)

    assert isinstance(body['total_pages'], int) and body['total_pages'] > 0 and body['total_pages']
    assert isinstance(body['current_page'], int) and body['current_page'] > 0 and body['current_page'] <= body['total_pages']
    assert isinstance(body['total_count'], int) and body['total_count'] > 0 and body['total_count'] >= len(body['accounts'])
