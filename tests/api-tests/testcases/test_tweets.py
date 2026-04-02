import pytest

from apis.tweets.apis import (
    CreateANewTweetAPI,
    UpdateATweetAPI,
    DeleteATweetAPI,
    ListAllTweetsAPI,
    GetTweetDetailAPI,
    LikeOrUnlikeATweetAPI,
)
from conftest import assert_response, resolve_cache_refs


def _is_error_case(case):
    sc = case["assert"]["status_code"]
    if isinstance(sc, list):
        return all(s >= 400 for s in sc)
    return sc >= 400


class TestCreateTweet:
    @pytest.mark.tweets
    @pytest.mark.smoke
    def test_create_tweet(self, load_test_data):
        cases = [c for c in load_test_data("tweets.yaml") if "create" in c["name"]]
        for case in cases:
            case = resolve_cache_refs(case)
            req = CreateANewTweetAPI.RequestBodyModel(**case["request"])
            is_error = _is_error_case(case)
            kwargs = {"response": None} if is_error else {}
            res = CreateANewTweetAPI(request_body=req, **kwargs).send()

            if is_error:
                assert_response(case, res)
            else:
                assert_response(case, res, res.response_model)


class TestListTweets:
    @pytest.mark.tweets
    @pytest.mark.smoke
    def test_list_tweets(self, load_test_data):
        cases = [c for c in load_test_data("tweets.yaml") if "list" in c["name"]]
        for case in cases:
            case = resolve_cache_refs(case)
            if case["request"]:
                query_params = ListAllTweetsAPI.QueryParams(**case["request"])
                res = ListAllTweetsAPI(query_params=query_params).send()
            else:
                res = ListAllTweetsAPI().send()

            assert_response(case, res, res.response_model)


class TestTweetDetail:
    @pytest.mark.tweets
    def test_get_tweet_detail(self, load_test_data):
        cases = [c for c in load_test_data("tweets.yaml") if "detail" in c["name"]]
        for case in cases:
            case = resolve_cache_refs(case)
            path_params = GetTweetDetailAPI.PathParams(**case["path_params"])
            is_error = _is_error_case(case)
            kwargs = {"response": None} if is_error else {}
            res = GetTweetDetailAPI(path_params=path_params, **kwargs).send()

            if is_error:
                assert_response(case, res)
            else:
                assert_response(case, res, res.response_model)


class TestUpdateTweet:
    @pytest.mark.tweets
    def test_update_tweet(self, load_test_data):
        cases = [c for c in load_test_data("tweets.yaml") if "update" in c["name"]]
        for case in cases:
            case = resolve_cache_refs(case)
            path_params = UpdateATweetAPI.PathParams(**case["path_params"])
            req = UpdateATweetAPI.RequestBodyModel(**case["request"])
            is_error = _is_error_case(case)
            kwargs = {"response": None} if is_error else {}
            res = UpdateATweetAPI(path_params=path_params, request_body=req, **kwargs).send()

            if is_error:
                assert_response(case, res)
            else:
                assert_response(case, res, res.response_model)


class TestLikeTweet:
    @pytest.mark.tweets
    def test_like_tweet(self, load_test_data):
        cases = [c for c in load_test_data("tweets.yaml") if "like" in c["name"]]
        for case in cases:
            case = resolve_cache_refs(case)
            req = LikeOrUnlikeATweetAPI.RequestBodyModel(**case["request"])
            res = LikeOrUnlikeATweetAPI(request_body=req).send()
            assert_response(case, res)


class TestDeleteTweet:
    @pytest.mark.tweets
    @pytest.mark.last
    def test_delete_tweet(self, load_test_data):
        cases = [c for c in load_test_data("tweets.yaml") if "delete" in c["name"]]
        for case in cases:
            case = resolve_cache_refs(case)
            path_params = DeleteATweetAPI.PathParams(**case["path_params"])
            res = DeleteATweetAPI(path_params=path_params).send()
            assert_response(case, res, res.response_model)
