from concurrent.futures import ThreadPoolExecutor
from fastapi.testclient import TestClient
from app import app
from storage import transaction

c = TestClient(app)


def reserve(code):
    return c.post("/holds", json={"seat": code})


def test_dispute():
    with ThreadPoolExecutor(8) as pool:
        res = list(pool.map(reserve, ["A1"] * 8))
    assert sorted(r.status_code for r in res) == [201] + [409] * 7
    data = next(r.json() for r in res if r.is_success)
    receipt = c.post("/tickets", json=data).json()
    assert receipt["price"] == 12000
    assert c.post("/tickets", json=data).json() == receipt
    assert c.post("/release", json=data).status_code == 409
    assert reserve("A1").status_code == 409


def test_expire():
    data = reserve("C3").json()
    with transaction(True) as db:
        db.execute("UPDATE seats SET expires=0 WHERE code='C3'")
    assert c.post("/tickets", json=data).status_code == 410
    new = reserve("C3").json()
    assert c.post("/tickets", json=data).status_code == 404
    assert c.post("/release", json=new).is_success
    assert reserve("C3").is_success
