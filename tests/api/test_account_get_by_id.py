from tests.helpers.factories import *
from uuid import uuid4
import httpx
from tests.helpers.asserts import assert_error
import pytest

def test_account_get_by_id_success(rand_client: httpx.Client, make_acc):
    acc = make_acc(role="student")
    resp = rand_client.get(f"api/v1/account/{acc["id"]}/get")
    
    assert_error(resp, 200)
    
    body = resp.json()
    assert isinstance(body["role"], str) and body["role"] and body["role"] == acc["role"]
    assert isinstance(body["name"], str) and body["name"] and body["name"] == acc["name"]
    assert isinstance(body["email"], str) and body["email"] and body["email"] == acc["email"]

@pytest.mark.parametrize(
    "acc_id,status", [
        ("bad_id", 404)
    ], ids=["wrong_account_id"]
)
def test_account_get_by_id_failure(rand_client: httpx.Client, acc_id, status):
    resp = rand_client.get(f"api/v1/account/{acc_id}/get")
    
    assert_error(resp, status)

