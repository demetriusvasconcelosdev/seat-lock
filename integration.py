"""Teste HTTP ponta a ponta com a pilha local ativa."""

import json
from urllib.request import Request, urlopen
from urllib.error import HTTPError


def http(path="", data=None, status=200):
    req = Request(
        "http://127.0.0.1:8080" + path,
        json.dumps(data).encode() if data else None,
        {"Content-Type": "application/json"},
    )
    try:
        with urlopen(req, timeout=4) as res:
            assert res.status == status
            return json.load(res)
    except HTTPError as exc:
        assert exc.code == status


from concurrent.futures import ThreadPoolExecutor


def book(_):
    try:
        with urlopen(
            Request(
                "http://127.0.0.1:8080/holds",
                b'{"seat":"A1"}',
                {"Content-Type": "application/json"},
            ),
            timeout=5,
        ) as res:
            return json.load(res)
    except HTTPError as exc:
        assert exc.code == 409


assert http("/sessions/jazz")["premium"] == 12000
with ThreadPoolExecutor(8) as pool:
    orders = [x for x in pool.map(book, range(8)) if x]
assert len(orders) == 1
hold = orders[0]
first = http("/tickets", hold)
assert first["price"] == 12000 and http("/tickets", hold) == first
http("/release", hold, 409)
second = http("/holds", {"seat": "C1"}, 201)
http("/release", second)
http("/tickets", second, 404)
print("OK · parceiro, disputa, emissão, liberação")
