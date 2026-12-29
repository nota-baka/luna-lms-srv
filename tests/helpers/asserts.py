import httpx

def assert_error(resp: httpx.Response, status: int):
    assert resp.status_code == status, resp.text
