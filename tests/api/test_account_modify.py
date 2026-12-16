from tests.helpers.factories import randw
from tests.helpers.factories import *
from uuid import uuid4
import httpx
from tests.helpers.asserts import assert_error
import pytest

@pytest.mark.parametrize(
    "role,name,email,password", [
        ("", "", "", ""),
        ("student", "", "", ""),
        ("course_manager", "", "", ""),
        ("moderator", "", "", ""),
        ("moderator", f"John {randw()}", "", ""),
        ("moderator", "", f"{randw()}@example.com", ""),
        ("moderator", "", "", randw()),
        ("moderator", f"John {randw()}", f"{randw()}@example.com", ""),
        ("moderator", f"John {randw()}", "", randw()),
        ("moderator", f"John {randw()}", f"{randw()}@example.com", randw()),
        ("", f"John {randw()}", "", ""),
        ("", f"John {randw()}", f"{randw()}@example.com", ""),
        ("", f"John {randw()}", "", randw()),
        ("", f"John {randw()}", f"{randw()}@example.com", randw()),
        ("", "", f"{randw()}@example.com", ""),
        ("", "", f"{randw()}@example.com", randw()),
        ("", "", "", randw()),
    ], ids=["empty", "role_student", "role_course_manager", "role_moderator", "role-name", "role-email", "role-password",
        "role-name-email", "role-name-password", "role-name-email-password", "name", "name-email", "name-password", "name-email-password",
        "email", "email-password", "password"]
)
def test_account_modify_success(admin_client: httpx.Client, make_acc, role: str, name: str, email: str, password: str):
    acc = make_acc(role="student")
    
    # TODO: add test for self-modification
    modif_acc = {}
    if role != "":
        modif_acc["role"] = role
        acc["role"] = role
    if name != "":
        modif_acc["name"] = name
        acc["name"] = name
    if email != "":
        modif_acc["email"] = email
        acc["email"] = email
    if password != "":
        modif_acc["password"] = password
        acc["password"] = password
    
    resp = admin_client.patch(f"/api/v1/account/{acc["id"]}/modify", json=modif_acc)

    assert_error(resp, 204)
    
    resp = admin_client.get(f"/api/v1/account/{acc["id"]}/get")

    resp.raise_for_status()
    
    body = resp.json()
    assert body["role"] == acc["role"]
    assert body["name"] == acc["name"]
    assert body["email"] == acc["email"]
    
    # TODO: Add check if account can be logged in with changed password

@pytest.mark.parametrize(
    "role,email,status", [
        ("administrator", "", 403),
        ("moderator", "admin@example.com", 409),
    ], ids=["not_enough_rights", "email_already_taken"]
)
def test_account_modify_failure(admin_client: httpx.Client, make_acc, role: str, email: str, status: int):
    acc = make_acc(role="student")
    
    # TODO: add test for self-modification
    modif_acc = {}
    if role != "":
        modif_acc["role"] = role
    if email != "":
        modif_acc["email"] = email
    
    resp = admin_client.patch(f"/api/v1/account/{acc["id"]}/modify", json=modif_acc)

    assert_error(resp, status)    
    
    # Verify that account was not modified
    resp = admin_client.get(f"/api/v1/account/{acc["id"]}/get")

    resp.raise_for_status()
    
    body = resp.json()
    assert body["role"] == acc["role"]
    assert body["name"] == acc["name"]
    assert body["email"] == acc["email"]
    
    # TODO: Add check if account can be logged in with changed password
