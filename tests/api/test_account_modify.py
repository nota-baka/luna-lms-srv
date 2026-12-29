from tests.helpers.factories import make_client_with_acc
from tests.helpers.asserts import assert_error
from tests.helpers.factories import *
import httpx
import pytest

@pytest.mark.parametrize(
    "role,name,email,password", [
        ("", "", "", ""),
        ("moderator", "", "", ""),
        ("moderator", f"John {randw()}", "", ""),
        ("moderator", f"John {randw()}", f"{randw()}@example.com", randw()),
        ("", f"John {randw()}", f"{randw()}@example.com", randw()),
        ("", "", "", randw()),
    ], ids=["empty", "role", "role_name", "role_name_email_password", "name_email_password", "password"]
)
def test_account_modify_success(admin_client: httpx.Client, make_acc, role: str, name: str, email: str, password: str):
    acc = make_acc(role="student")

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

    resp = admin_client.patch(f"/api/v1/admin/account/{acc["id"]}/modify", json=modif_acc)

    assert_error(resp, 204)

@pytest.mark.parametrize(
    "self_modif,role,email,status", [
        (False, "administrator", "", 403),
        (True, "", "", 403),
        (False, "moderator", "admin@example.com", 409),
    ], ids=["not_enough_rights", "self_modification", "email_already_taken"]
)
def test_account_modify_failure(admin_client: httpx.Client, make_acc, make_client_with_acc, self_modif: bool, role: str, email: str, status: int):

    client: httpx.Client
    acc: dict
    if self_modif:
        client, acc = make_client_with_acc(role="moderator")
    else:
        client = admin_client
        acc = make_acc(role="student")

    modif_acc = {}
    if role != "":
        modif_acc["role"] = role
    if email != "":
        modif_acc["email"] = email

    resp = client.patch(f"/api/v1/admin/account/{acc["id"]}/modify", json=modif_acc)

    assert_error(resp, status)

@pytest.mark.parametrize(
    "name,email,password", [
        ("", "", ""),
        (f"John {randw()}", "", ""),
        (f"John {randw()}", f"{randw()}@example.com", randw()),
        ("", "", randw()),
    ], ids=["empty", "name", "name_email_password", "password"]
)
def test_account_self_modify_success(make_client_with_acc,  name: str, email: str, password: str):
    client, acc = make_client_with_acc(role="student")

    modif_acc = {}
    if name != "":
        modif_acc["name"] = name
        acc["name"] = name
    if email != "":
        modif_acc["email"] = email
        acc["email"] = email
    if password != "":
        modif_acc["password"] = password
        acc["password"] = password

    resp = client.patch(f"/api/v1/account/modify", json=modif_acc)

    assert_error(resp, 204)

@pytest.mark.parametrize(
    "email,status", [
        ("admin@example.com", 409),
    ], ids=["email_already_taken"]
)
def test_account_self_modify_failure(make_client_with_acc, email: str, status: int):
    client, acc = make_client_with_acc(role="student")

    modif_acc = {}
    if email != "":
        modif_acc["email"] = email
        acc["email"] = email

    resp = client.patch(f"/api/v1/account/modify", json=modif_acc)

    assert_error(resp, status)
