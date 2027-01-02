from tests.helpers.asserts import assert_error
from tests.helpers.factories import *
import httpx
import pytest

@pytest.mark.parametrize(
    'acc_num',[
        (0),
        (1),
        (2)
    ], ids=['zero_accounts', 'one_account', 'two_accounts']
)
def test_course_participants_add_success(admin_client: httpx.Client, make_acc, make_crs, acc_num: int):
    crs = make_crs()

    accs: list[str] = []
    for i in range(acc_num):
        accs.append(make_acc(role='student')['id'])

    json = {
        'accounts_ids': accs
    }

    resp = admin_client.put(f'/api/v1/admin/course/{crs['id']}/participants/add', json=json)

    assert_error(resp, 204)

@pytest.mark.parametrize(
    'as_admin,accs,accs_role,crs_id,status', [
        (False, [], 'student', '', 403),
        (True, ['bad_id', 'bad_id2'], 'student', '', 404),
        (True, [], 'course_manager', '', 404),
        (True, [], 'student', 'bad_id', 404)
    ], ids=['not_authorised_operation', 'non_existent_accounts', 'adding_not_student', 'non_existent_course']
)
def test_course_participants_add_failure(admin_client: httpx.Client, rand_client: httpx.Client, make_acc, make_crs, as_admin: bool, accs: list[str], accs_role: str, crs_id: str, status: int):
    if crs_id == '':
        crs_id = make_crs()['id']

    client: httpx.Client
    if as_admin:
        client = admin_client
    else:
        client = rand_client

    if len(accs) == 0:
        accs.append(make_acc(role=accs_role)['id'])
        accs.append(make_acc(role=accs_role)['id'])

    json = {
        'accounts_ids': accs
    }

    resp = client.put(f'/api/v1/admin/course/{crs_id}/participants/add', json=json)

    assert_error(resp, status)
