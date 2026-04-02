import pytest

from apis.comments.apis import CreateACommentAPI, LikeOrUnlikeACommentAPI
from conftest import assert_response


class TestCreateComment:
    @pytest.mark.comments
    @pytest.mark.smoke
    def test_create_comment(self, load_test_data):
        cases = [c for c in load_test_data("comments.yaml") if "create_comment" in c["name"]]
        for case in cases:
            req = CreateACommentAPI.RequestBodyModel(**case["request"])
            res = CreateACommentAPI(request_body=req).send()
            assert_response(case, res)


class TestLikeComment:
    @pytest.mark.comments
    def test_like_comment(self, load_test_data):
        cases = [c for c in load_test_data("comments.yaml") if "like_comment" in c["name"]]
        for case in cases:
            req = LikeOrUnlikeACommentAPI.RequestBodyModel(**case["request"])
            res = LikeOrUnlikeACommentAPI(request_body=req).send()
            assert_response(case, res)
