from tests.conftest import admin_client
from tests.helpers.asserts import assert_error
from tests.helpers.factories import *
import httpx
import pytest

def test_account_remove_restore_success(admin_client: httpx.Client, make_acc):
    acc = make_acc(role='student')

    resp = admin_client.delete(f'/api/v1/admin/account/{acc['id']}/remove')
    assert_error(resp, 204)

    resp = admin_client.post(f'/api/v1/admin/account/{acc['id']}/restore')
    assert_error(resp, 204)

@pytest.mark.parametrize('id', [('bad_id')], ids=['unknown_account'])
def test_account_remove_restore_failure(admin_client: httpx.Client, make_acc, id: str):
    acc = make_acc()
    target_id = acc['id'] if id == '' else id

    resp = admin_client.delete(f'/api/v1/admin/account/{target_id}/remove')
    assert_error(resp, 404)

    resp = admin_client.post(f'/api/v1/admin/account/{target_id}/restore')
    assert_error(resp, 404)
