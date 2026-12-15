import os
import uuid
import httpx
import pytest

@pytest.fixture(scope="session")
def base_url() -> str:
    return os.getenv("LUNA_TEST_API_URL", "http://localhost:8080").rstrip("/")

@pytest.fixture(scope="session")
def admin_cookies(base_url: str, timeout: float = 10.0) -> httpx.Cookies:
    with httpx.Client(base_url=base_url, timeout=timeout) as login_client:
        resp = login_client.post(
            "/api/v1/auth/login",
            json={
                "email": os.getenv("LUNA_TEST_ADMIN_EMAIL", "admin@example.com"),
                "password": os.getenv("LUNA_TEST_ADMIN_PASSWORD", "adminpass"),
            },
        )
        resp.raise_for_status()
        return httpx.Cookies(login_client.cookies)

@pytest.fixture
def admin_client(base_url: str, admin_cookies: httpx.Cookies, timeout: float = 10.0):
    with httpx.Client(
        base_url=base_url,
        cookies=admin_cookies,
        timeout=timeout,
    ) as client:
        yield client
    