import pytest

from apis.tweets.apis import (
    CreateANewTweetAPI,
    UpdateATweetAPI,
    DeleteATweetAPI,
    LikeOrUnlikeATweetAPI,
)
from conftest import assert_response, get_user_headers, resolve_cache_refs


def _is_error_case(case):
    sc = case["assert"]["status_code"]
    if isinstance(sc, list):
        return all(s >= 400 for s in sc)
    return sc >= 400


def _dispatch(case):
    case = resolve_cache_refs(case)
    name = case["name"]
    headers = get_user_headers(case.get("user", ""))
    is_error = _is_error_case(case)
    kwargs = {"response": None} if is_error else {}
    if headers:
        kwargs["headers"] = headers

    if "create" in name:
        req = CreateANewTweetAPI.RequestBodyModel(**case["request"])
        res = CreateANewTweetAPI(request_body=req, **kwargs).send()
    elif "update" in name:
        path_params = UpdateATweetAPI.PathParams(**case["path_params"])
        req = UpdateATweetAPI.RequestBodyModel(**case["request"])
        res = UpdateATweetAPI(path_params=path_params, request_body=req, **kwargs).send()
    elif "delete" in name:
        path_params = DeleteATweetAPI.PathParams(**case["path_params"])
        res = DeleteATweetAPI(path_params=path_params, **kwargs).send()
    elif "like" in name:
        req = LikeOrUnlikeATweetAPI.RequestBodyModel(**case["request"])
        res = LikeOrUnlikeATweetAPI(request_body=req, **kwargs).send()
    else:
        return

    if is_error:
        assert_response(case, res)
    else:
        assert_response(case, res, res.response_model)


class TestMultiUserTweets:
    @pytest.mark.tweets
    def test_multi_user_scenarios(self, load_test_data):
        cases = load_test_data("multi_user_tweets.yaml")
        for case in cases:
            _dispatch(case)
