from tests.conftest import admin_client
from tests.helpers.asserts import assert_error
from tests.helpers.factories import *
import httpx
import pytest

def test_course_remove_restore_success(admin_client: httpx.Client, make_crs):
    crs = make_crs()

    resp = admin_client.delete(f'/api/v1/admin/course/{crs['id']}/remove')
    assert_error(resp, 204)

    resp = admin_client.post(f'/api/v1/admin/course/{crs['id']}/restore')
    assert_error(resp, 204)

@pytest.mark.parametrize('id', [('bad_id')], ids=['unknown_course'])
def test_course_remove_restore_failure(admin_client: httpx.Client, make_crs, id: str):
    crs = make_crs()
    target_id = crs['id'] if id == '' else id

    resp = admin_client.delete(f'/api/v1/admin/course/{target_id}/remove')
    assert_error(resp, 404)

    resp = admin_client.post(f'/api/v1/admin/course/{target_id}/restore')
    assert_error(resp, 404)
