from tests.helpers.asserts import assert_error
import os
import httpx
import pytest

@pytest.fixture
def auth_client(base_url: str, timeout: float = 10.0):
    with httpx.Client(base_url=base_url, timeout=timeout) as client:
        yield client

def test_login_success(auth_client: httpx.Client):
    email = "alice@example.com"
    password = "alicepass"
    
    resp = auth_client.post(
        "/api/v1/auth/login",
        json={"email": email, "password": password},
    )
    
    assert_error(resp, 200)
    
    body = resp.json()
    assert isinstance(body["account_id"], str) and body["account_id"]
    assert isinstance(body["name"], str) and body["name"]
    assert isinstance(body["role"], str) and body["role"]
    
    assert "device_id" in auth_client.cookies
    assert auth_client.cookies["device_id"]
    
@pytest.mark.parametrize("email,password,status", [
    ("", "alicepass", 400),
    ("alice@example.com", "", 400),
    ("wrong@example.com", "alicepass", 401),
    ("alice@example.com", "wrongpass", 401),
], ids=["empty_email", "empty_password", "wrong_email", "wrong_password"])
def test_login_errors(auth_client: httpx.Client, email, password, status):
    resp = auth_client.post(
        "/api/v1/auth/login",
        json={"email": email, "password": password}
    )
    
    assert_error(resp, status)
