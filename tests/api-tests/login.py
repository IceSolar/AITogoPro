from typing import Union

from aomaker.session import BaseLogin
from aomaker.core.http_client import HTTPClient
from aomaker.storage import config, cache

from apis.auth.apis import UserLoginAPI
from apis.auth.models import DtoLoginResponse


class Login(BaseLogin):

    def login(self) -> Union[dict, str]:
        account = config.get("account")
        req = UserLoginAPI.RequestBodyModel(
            email=account["email"],
            password=account["password"]
        )
        res = UserLoginAPI(
            request_body=req,
            http_client=HTTPClient()
        ).send()
        cache.set("access_token", res.response_model.token)
        cache.set("refresh_token", res.response_model.refresh_token)
        return res.response_model.token

    def make_headers(self, resp_login: Union[dict, str]) -> dict:
        return {"Authorization": resp_login}
