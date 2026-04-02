import pytest

from apis.auth.apis import UserLoginAPI, RegisterANewUserAPI
from conftest import assert_response


def _is_error_case(case):
    sc = case["assert"]["status_code"]
    if isinstance(sc, list):
        return all(s >= 400 for s in sc)
    return sc >= 400


class TestRegister:
    @pytest.mark.auth
    @pytest.mark.smoke
    def test_register(self, load_test_data):
        cases = [c for c in load_test_data("auth.yaml") if "register" in c["name"]]
        for case in cases:
            req = RegisterANewUserAPI.RequestBodyModel(**case["request"])
            is_error = _is_error_case(case)
            kwargs = {"response": None} if is_error else {}
            res = RegisterANewUserAPI(request_body=req, **kwargs).send()

            if is_error:
                assert_response(case, res)
            else:
                assert_response(case, res, res.response_model)


class TestLogin:
    @pytest.mark.auth
    @pytest.mark.smoke
    def test_login(self, load_test_data):
        cases = [c for c in load_test_data("auth.yaml") if "login" in c["name"]]
        for case in cases:
            req = UserLoginAPI.RequestBodyModel(**case["request"])
            is_error = _is_error_case(case)
            kwargs = {"response": None} if is_error else {}
            res = UserLoginAPI(request_body=req, **kwargs).send()

            if is_error:
                assert_response(case, res)
            else:
                assert_response(case, res, res.response_model)
