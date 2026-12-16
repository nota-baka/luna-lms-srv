from tests.conftest import admin_client
from tests.helpers.factories import randw
from tests.helpers.factories import *
import httpx
from tests.helpers.asserts import assert_error
import pytest

def test_account_remove_success(admin_client: httpx.Client, make_acc):
    acc = make_acc(role="student")
    resp = admin_client.delete(f"/api/v1/account/{acc["id"]}/remove")
    
    assert_error(resp, 204)
    
    # Verifying if account was really deleted
    resp = admin_client.get(f"/api/v1/account/{acc["id"]}/get")
    
    assert_error(resp, 404)

@pytest.mark.parametrize(
    "id,role,status", [
        ("bad_id", "moderator", 404),
    ], ids=["unknown_account"]
)
def test_account_remove_failure(admin_client: httpx.Client, make_acc, id: str, role: str, status: str):
    acc = make_acc(role=role)
    
    target_id = ""
    if id == "":
        target_id = acc["id"]
    else:
        target_id = id

    resp = admin_client.delete(f"/api/v1/account/{target_id}/remove")
    
    assert_error(resp, status)
