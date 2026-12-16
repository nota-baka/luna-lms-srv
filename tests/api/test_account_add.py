from uuid import uuid4
import httpx
from tests.helpers.asserts import assert_error
import pytest

def test_account_add_success(admin_client: httpx.Client):
    acc = {
        "role": "student",
        "name": f"john {uuid4().hex[:8]}",
        "email": f"{uuid4().hex[:8]}@example.com",
        "password": uuid4().hex[:8],
    }
    resp = admin_client.put("/api/v1/account/add", json=acc)
    
    assert_error(resp, 200)
    
    body = resp.json()
    assert isinstance(body["account_id"], str) and body["account_id"]

@pytest.mark.parametrize("role,name,email,password,status", [
    ("", uuid4().hex[:8], f"{uuid4().hex[:8]}@example.com", uuid4().hex[:8], 400),
    ("student", "", f"{uuid4().hex[:8]}@example.com", uuid4().hex[:8], 400),
    ("student", uuid4().hex[:8], "", uuid4().hex[:8], 400),
    ("student", uuid4().hex[:8], f"{uuid4().hex[:8]}@example.com", "", 400),
    ("student", uuid4().hex[:8], uuid4().hex[:8], uuid4().hex[:8], 400),
    ("administrator", uuid4().hex[:8], f"{uuid4().hex[:8]}@example.com", uuid4().hex[:8], 401),
    ("student", uuid4().hex[:8], "alice@example.com", uuid4().hex[:8], 409),
], ids=["empty_role", "empty_name", "empty_email", "empty_password", "invalid_email", "unauthorized_operation", "already_taken_email"])
def test_account_add_failure(admin_client: httpx.Client, role, name, email, password, status):
    acc = {
        "role": role,
        "name": name,
        "email": email,
        "password": password,
    }
    resp = admin_client.put("/api/v1/account/add", json=acc)
    
    assert_error(resp, status)
