from collections.abc import Callable
from datetime import datetime, timedelta, timezone
from tests.conftest import admin_client
from uuid import uuid4
from zoneinfo import ZoneInfo
import httpx
import pytest

@pytest.fixture
def rand_acc(admin_client: httpx.Client, role: str = 'student') -> dict:
    acc = {
        'role': role,
        'name': f'john {uuid4().hex[:8]}',
        'email': f'{uuid4().hex[:8]}@example.com',
        'password': uuid4().hex[:8],
    }
    resp = admin_client.put('/api/v1/admin/account/add', json=acc)
    resp.raise_for_status()

    data = resp.json()
    acc['id'] = data['account_id']
    yield acc

@pytest.fixture
def rand_cookies(base_url: str, rand_acc: dict, timeout: float = 10.0) -> httpx.Cookies:
    with httpx.Client(base_url=base_url, timeout=timeout) as login_client:
        resp = login_client.post(
            '/api/v1/auth/login',
            json={
                'email': rand_acc['email'],
                'password': rand_acc['password'],
            },
        )
        resp.raise_for_status()
        yield httpx.Cookies(login_client.cookies)

@pytest.fixture
def rand_client(base_url: str, rand_cookies: httpx.Cookies, timeout: float = 10.0) -> httpx.Client:
    with httpx.Client(base_url=base_url, cookies=rand_cookies, timeout=timeout,) as client:
        yield client

@pytest.fixture
def make_acc(admin_client: httpx.Client) -> Callable[[str], dict]:
    def _create_acc(role: str = 'student') -> dict:
        acc = {
            'role': role,
            'name': f'john {uuid4().hex[:8]}',
            'email': f'{uuid4().hex[:8]}@example.com',
            'password': uuid4().hex[:8],
        }
        resp = admin_client.put('/api/v1/admin/account/add', json=acc)
        resp.raise_for_status()

        body = resp.json()
        acc['id'] = body['account_id']
        return acc

    return _create_acc

@pytest.fixture
def make_crs(admin_client: httpx.Client) -> Callable[[str, str, list[str], str, str], dict]:
    def _create_crs(title: str = None, description: str = None, keywords: list[str] = None, starts_at: str = None, ends_at: str = None) -> dict:
        if title is None:
            title = randw()

        if description is None:
            description = randw()

        if keywords is None:
            keywords = [randw(), randw()]

        if starts_at is None:
            starts_at = (datetime.now(tz=ZoneInfo('Asia/Singapore')) + timedelta(days=5)).isoformat()

        crs = {
            'title': title,
            'description': description,
            'keywords': keywords,
            'starts_at': starts_at,
        }

        if ends_at != None:
            crs['ends_at'] = ends_at

        resp = admin_client.put('/api/v1/admin/course/add', json=crs)
        resp.raise_for_status()

        body = resp.json()
        crs['id'] = body['course_id']

        return crs

    return _create_crs

@pytest.fixture
def add_crs_part(admin_client: httpx.Client) -> Callable[[str, list[str]], None]:
    def _add_crs_part(crs_id: str, parts_ids: list[str]) -> None:
        json = {
            'accounts_ids': parts_ids
        }
        resp = admin_client.put(f'/api/v1/admin/course/{crs_id}/participants/add', json=json)
        resp.raise_for_status()

    return _add_crs_part

@pytest.fixture
def popul_parts(make_acc, add_crs_part) -> Callable[[str, int], list[dict]]:
    def _popul_parts(crs_id: str, parts_num: int = 10) -> list[dict]:
        accs: list[dict] = []
        accs_ids: list[str] = []

        for i in range(parts_num):
            acc: dict = make_acc(role='student')
            del acc['password']
            del acc['role']

            accs.append(acc)
            accs_ids.append(acc['id'])

        add_crs_part(crs_id, accs_ids)

        return accs

    return _popul_parts

@pytest.fixture
def add_crs_mans(admin_client: httpx.Client) -> Callable[[str, list[str]], None]:
    def _add_crs_mans(crs_id: str, mans_ids: list[str]) -> None:
        json = {
            'accounts_ids': mans_ids
        }
        resp = admin_client.put(f'/api/v1/admin/course/{crs_id}/managers/add', json=json)
        resp.raise_for_status()

    return _add_crs_mans

@pytest.fixture
def popul_mans(make_acc, add_crs_mans) -> Callable[[str, int], list[dict]]:
    def _popul_mans(crs_id: str, mans_num: int = 10) -> list[dict]:
        accs: list[dict] = []
        accs_ids: list[str] = []

        for i in range(mans_num):
            acc: dict = make_acc(role='course_manager')
            del acc['password']
            del acc['role']

            accs.append(acc)
            accs_ids.append(acc['id'])

        add_crs_mans(crs_id, accs_ids)

        return accs

    return _popul_mans

@pytest.fixture
def make_client_with_acc(
    base_url: str,
    make_acc,
    timeout: float = 10.0,
) -> Callable[[str], tuple[httpx.Client, dict]]:
    created_clients: list[httpx.Client] = []

    def _make_client_with_acc(role: str = 'student') -> tuple[httpx.Client, dict]:
        acc = make_acc(role=role)
        cookies = httpx.Cookies()

        with httpx.Client(base_url=base_url, timeout=timeout) as login_client:
            resp = login_client.post(
                '/api/v1/auth/login',
                json={
                    'email': acc['email'],
                    'password': acc['password'],
                },
            )
            resp.raise_for_status()
            cookies = httpx.Cookies(login_client.cookies)

        client = httpx.Client(base_url=base_url, cookies=cookies, timeout=timeout)
        created_clients.append(client)
        return client, acc

    try:
        yield _make_client_with_acc
    finally:
        for client in created_clients:
            client.close()

@pytest.fixture
def make_task(admin_client: httpx.Client) -> Callable[[str, str, bool, str, str, int], dict]:
    def _make_task(crs_id: str, title: str = None, visible: bool = False, starts_at: str = None, ends_at: str = None, max_session_time: int = None) -> dict:
        task: dict = {}
        task['title'] = title if title is not None else randw()
        task['visible'] = visible
        task['starts_at'] = starts_at if starts_at is not None else rel_isotime(days=10)
        if ends_at is not None:
            task['ends_at'] = ends_at
        if max_session_time is not None:
            task['max_session_time'] = max_session_time

        resp = admin_client.put(f'/api/v1/course/{crs_id}/task/add', json=task)
        resp.raise_for_status()

        body = resp.json()

        task['id'] = body['task_id']
        return task

    return _make_task

@pytest.fixture
def popul_tasks(make_task) -> Callable[[str, int, bool], list[dict]]:
    def _popul_tasks(crs_id: str, tasks_num: int = 10, visible: bool = False) -> list[dict]:
        tasks: list[dict] = []

        for i in range(tasks_num):
            task: dict = make_task(crs_id=crs_id, visible=visible)
            tasks.append(task)

        return tasks

    return _popul_tasks

def randw(len: int = 8) -> str:
    return uuid4().hex[:len]

def rel_isotime(days: int = 5) -> str:
    return (datetime.now(tz=ZoneInfo('Asia/Singapore')) + timedelta(days=days)).isoformat()

ZERO_TIME: str = datetime(1, 1, 1, tzinfo=timezone.utc).isoformat()
