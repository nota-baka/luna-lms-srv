from tests.helpers.asserts import assert_error
from tests.helpers.factories import *
from tests.helpers.factories import popul_parts, make_crs, admin_client
import httpx
import pytest

def test_course_participants_remove_success(admin_client: httpx.Client, popul_parts, make_crs):
    crs = make_crs()

    accs: list[dict] = popul_parts(crs['id'], 5)

    accs_ids: list[str] = []
    for a in accs:
        accs_ids.append(a['id'])

    json = {
        'accounts_ids': accs_ids
    }

    resp = admin_client.post(f'/api/v1/admin/course/{crs['id']}/participants/remove', json=json)

    assert_error(resp, 204)

@pytest.mark.parametrize(
    'unknown_crs,unknown_acc,status', [
        (False, True, 400),
        (True, False, 404),
    ], ids=['unknown_course', 'unknown_account'],
)
def test_course_participants_remove_failure(admin_client: httpx.Client, make_crs, popul_parts, unknown_crs: bool, unknown_acc: bool, status: int):
    crs = make_crs()
    accs = popul_parts(crs['id'], 5)

    crs_id: str
    if unknown_crs:
        crs_id = 'bad_id'
    else:
        crs_id = crs['id']

    accs_ids: list[str] = []

    if unknown_acc:
        accs_ids.append('bad_id')
    else:
        for a in accs:
            accs_ids.append(a['id'])

    json = {
        'accounts_ids': accs_ids
    }

    resp = admin_client.post(f'/api/v1/admin/course/{crs_id}/participants/remove', json=json)

    assert_error(resp, status)
