from tests.helpers.asserts import assert_error
from tests.helpers.factories import randw
import httpx
import pytest

def test_account_add_success(admin_client: httpx.Client):
    acc = {
        'role': 'student',
        'name': f'john {randw()}',
        'email': f'{randw()}@example.com',
        'password': randw(),
    }
    resp = admin_client.put('/api/v1/admin/account/add', json=acc)

    assert_error(resp, 200)

    body = resp.json()
    assert isinstance(body['account_id'], str) and body['account_id']

@pytest.mark.parametrize('role,name,email,password,status', [
    ('', randw(), f'{randw()}@example.com', randw(), 400),
    ('student', '', f'{randw()}@example.com', randw(), 400),
    ('student', randw(), '', randw(), 400),
    ('student', randw(), f'{randw()}@example.com', '', 400),
    ('student', randw(), randw(), randw(), 400),
    ('administrator', randw(), f'{randw()}@example.com', randw(), 403),
    ('student', randw(), 'alice@example.com', randw(), 409),
], ids=['empty_role', 'empty_name', 'empty_email', 'empty_password', 'invalid_email', 'unauthorized_operation', 'already_taken_email'])
def test_account_add_failure(admin_client: httpx.Client, role: str, name: str, email: str, password: str, status: int):
    acc = {
        'role': role,
        'name': name,
        'email': email,
        'password': password,
    }
    resp = admin_client.put('/api/v1/admin/account/add', json=acc)

    assert_error(resp, status)
