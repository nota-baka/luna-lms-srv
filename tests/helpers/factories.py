import httpx
from uuid import uuid4
from tests.conftest import admin_client
import pytest
from collections.abc import Callable

@pytest.fixture
def rand_acc(admin_client: httpx.Client, role: str = "student") -> dict:
    acc = {
        "role": role,
        "name": f"john {uuid4().hex[:8]}",
        "email": f"{uuid4().hex[:8]}@example.com",
        "password": uuid4().hex[:8],
    }
    resp = admin_client.put("/api/v1/account/add", json=acc)
    resp.raise_for_status()

    data = resp.json()
    acc["id"] = data["account_id"]
    yield acc

@pytest.fixture
def rand_cookies(base_url: str, rand_acc: dict, timeout: float = 10.0) -> httpx.Cookies:
    with httpx.Client(base_url=base_url, timeout=timeout) as login_client:
        resp = login_client.post(
            "/api/v1/auth/login",
            json={
                "email": rand_acc["email"],
                "password": rand_acc["password"],
            },
        )
        resp.raise_for_status()
        yield httpx.Cookies(login_client.cookies)

@pytest.fixture
def rand_client(base_url: str, rand_cookies: httpx.Cookies, timeout: float = 10.0):
    with httpx.Client(base_url=base_url, cookies=rand_cookies, timeout=timeout,) as client:
        yield client    

@pytest.fixture
def make_acc(admin_client: httpx.Client) -> Callable[[str], dict]:
    def _create_acc(role: str = "student") -> dict:
        acc = {
            "role": role,
            "name": f"john {uuid4().hex[:8]}",
            "email": f"{uuid4().hex[:8]}@example.com",
            "password": uuid4().hex[:8],
        }
        resp = admin_client.put("/api/v1/account/add", json=acc)
        resp.raise_for_status()

        data = resp.json()
        acc["id"] = data["account_id"]
        return acc

    return _create_acc

def randw(len: int = 8):
    return uuid4().hex[:8]
