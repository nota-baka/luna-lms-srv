from tests.conftest import admin_client
from tests.helpers.asserts import assert_error
from tests.helpers.factories import *
import httpx
import pytest

def test_account_remove_success(admin_client: httpx.Client, make_acc):
    acc = make_acc(role="student")

    resp = admin_client.delete(f"/api/v1/admin/account/{acc["id"]}/remove")

    resp.raise_for_status()

    resp = admin_client.post(f"/api/v1/admin/account/{acc["id"]}/restore")

    assert_error(resp, 204)

def test_account_remove_failure(admin_client: httpx.Client, make_acc):
    acc = make_acc(role="student")

    resp = admin_client.post(f"/api/v1/admin/account/bad_id/restore")

    assert_error(resp, 404)
