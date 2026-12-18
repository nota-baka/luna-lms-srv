from collections.abc import Callable
from datetime import datetime, timedelta
from tests.conftest import admin_client
from uuid import uuid4
from zoneinfo import ZoneInfo
import httpx
import pytest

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

        body = resp.json()
        acc["id"] = body["account_id"]
        return acc

    return _create_acc

@pytest.fixture
def make_crs(admin_client: httpx.Client, make_acc) -> Callable[[str], dict]:
    def _create_crs(title: str = randw(), description: str = randw(), keywords: list = [randw(), randw()], starts_at: str = (datetime.now(tz=ZoneInfo("Asia/Singapore")) + timedelta(days=5)).isoformat(), ends_at: str = None, managers: list = [make_acc(role="course_manager")["id"], make_acc(role="course_manager")["id"]]) -> dict:
        crs = {
            "title": title,
            "description": description,
            "keywords": keywords,
            "starts_at": starts_at,
        }

        if ends_at != None:
            crs["ends_at"] = ends_at.isoformat()

        if len(managers) != 0:
            crs["course_managers"] = managers

        resp = admin_client.put("/api/v1/course/add", json=crs)        
        resp.raise_for_status()

        body = resp.json()
        crs["id"] = body["course_id"]

        return crs

    return _create_crs

def randw(len: int = 8):
    return uuid4().hex[:8]
