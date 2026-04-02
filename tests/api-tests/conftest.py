import re
import uuid

import pytest
import yaml
from aomaker.core.http_client import HTTPClient
from aomaker.storage import cache

from apis.auth.apis import UserLoginAPI, RegisterANewUserAPI

MULTI_USERS = [
    {"key": "user_A", "email": "user_A_test@example.com", "password": "123456", "username": "user_A_test"},
    {"key": "user_B", "email": "user_B_test@example.com", "password": "123456", "username": "user_B_test"},
]


@pytest.fixture(scope="session", autouse=True)
def setup_multi_users():
    for u in MULTI_USERS:
        req = RegisterANewUserAPI.RequestBodyModel(
            email=u["email"],
            username=u["username"],
            password=u["password"],
            password_confirm=u["password"]
        )
        RegisterANewUserAPI(request_body=req, response=None).send()

        login_req = UserLoginAPI.RequestBodyModel(email=u["email"], password=u["password"])
        res = UserLoginAPI(request_body=login_req, http_client=HTTPClient()).send()
        cache.set(f"{u['key']}_token", res.response_model.token)


def _resolve_vars(data):
    if isinstance(data, dict):
        return {k: _resolve_vars(v) for k, v in data.items()}
    if isinstance(data, list):
        return [_resolve_vars(i) for i in data]
    if isinstance(data, str):
        m = re.fullmatch(r'\$\{(\w+(?:\.\w+)?)\}', data)
        if m:
            var = m.group(1)
            if var == "uuid":
                return uuid.uuid4().hex[:8]
            if var.startswith("cache."):
                return data
            if var.startswith("token."):
                return cache.get(f"{var[6:]}_token")
        def replacer(m2):
            var = m2.group(1)
            if var == "uuid":
                return uuid.uuid4().hex[:8]
            if var.startswith("cache."):
                return m2.group(0)
            if var.startswith("token."):
                val = cache.get(f"{var[6:]}_token")
                return str(val) if val is not None else ""
            return m2.group(0)
        return re.sub(r'\$\{(\w+(?:\.\w+)?)\}', replacer, data)
    return data


def load_yaml_data(filename):
    path = f"data/api_data/{filename}"
    with open(path, "r", encoding="utf-8") as f:
        data = yaml.safe_load(f)
    return [_resolve_vars(d) for d in data]


@pytest.fixture
def load_test_data():
    def _load(filename):
        return load_yaml_data(filename)
    return _load


def get_user_headers(user_key):
    token = cache.get(f"{user_key}_token")
    if token:
        return {"Authorization": token}
    return {}


def resolve_cache_refs(data):
    if isinstance(data, dict):
        return {k: resolve_cache_refs(v) for k, v in data.items()}
    if isinstance(data, list):
        return [resolve_cache_refs(i) for i in data]
    if isinstance(data, str):
        m = re.fullmatch(r'\$\{cache\.(\w+)\}', data)
        if m:
            return cache.get(m.group(1))
        def replacer(match):
            val = cache.get(match.group(1))
            return str(val) if val is not None else ""
        return re.sub(r'\$\{cache\.(\w+)\}', replacer, data)
    return data


def assert_response(case, res, res_model=None):
    expected = case["assert"]
    status_code = expected["status_code"]
    actual_status = res.cached_response.status_code

    if isinstance(status_code, list):
        assert actual_status in status_code, \
            f"[{case['title']}] 状态码 {actual_status} 不在 {status_code} 中"
    else:
        assert actual_status == status_code, \
            f"[{case['title']}] 状态码 {actual_status} != 期望 {status_code}"

    fields = expected.get("fields", {})
    if fields and res_model:
        for key, expect_val in fields.items():
            actual = getattr(res_model, key, None)
            if expect_val == "not_null":
                assert actual is not None, f"[{case['title']}] 字段 {key} 不能为空"
            elif isinstance(expect_val, str) and expect_val.startswith("contains:"):
                sub = expect_val.split(":", 1)[1]
                assert sub in str(actual).lower(), \
                    f"[{case['title']}] 字段 {key} 不包含 '{sub}'"
            else:
                assert actual == expect_val, \
                    f"[{case['title']}] 字段 {key}: {actual} != {expect_val}"

    save_cfg = case.get("save")
    if save_cfg and res_model:
        value = getattr(res_model, save_cfg["field"], None)
        cache.set(save_cfg["key"], value)
