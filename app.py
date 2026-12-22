import secrets
import time
from fastapi import HTTPException
from pydantic import BaseModel, Field
from web import app
from storage import transaction

with transaction(True) as db:
    db.execute(
        "CREATE TABLE IF NOT EXISTS seats(code TEXT PRIMARY KEY,price INTEGER,token TEXT,expires INTEGER,ticket TEXT UNIQUE)"
    )
    db.executemany(
        "INSERT OR IGNORE INTO seats(code,price) VALUES (?,?)",
        [
            (row + str(i), 12000 if row in "AB" else 8000)
            for row in "ABCDE"
            for i in range(1, 9)
        ],
    )


@app.get("/seats", summary="Consultar mapa da sessão")
def seats():
    with transaction() as db:
        return [
            dict(x)
            for x in db.execute(
                "SELECT code,price,CASE WHEN ticket IS NOT NULL THEN 'vendido' WHEN expires>? THEN 'reservado' ELSE 'livre' END AS state FROM seats ORDER BY code",
                (int(time.time()),),
            )
        ]


class Choice(BaseModel):
    seat: str = Field(pattern="^[A-E][1-8]$")


@app.post("/holds", status_code=201, summary="Reservar poltrona por 3 minutos")
def hold(choice: Choice):
    with transaction(True) as db:
        now = int(time.time())
        token = secrets.token_urlsafe(24)
        result = db.execute(
            "UPDATE seats SET token=?,expires=? WHERE code=? AND ticket IS NULL AND (expires IS NULL OR expires<=?)",
            (token, now + 180, choice.seat, now),
        )
        if result.rowcount != 1:
            raise HTTPException(409, "Esta poltrona já foi escolhida")
        return {"token": token, "expires": now + 180, "seat": choice.seat}


class Reservation(BaseModel):
    token: str = Field(min_length=32, max_length=32)


def find(db, order):
    row = db.execute("SELECT * FROM seats WHERE token=?", (order.token,)).fetchone()
    if not row:
        raise HTTPException(404, "Reserva desconhecida")
    if not row["ticket"] and row["expires"] <= int(time.time()):
        raise HTTPException(410, "Tempo esgotado")
    return row


@app.post("/release", summary="Liberar reserva sem compra")
def release(order: Reservation):
    with transaction(True) as db:
        if find(db, order)["ticket"]:
            raise HTTPException(409, "Ingresso já emitido")
        db.execute(
            "UPDATE seats SET token=NULL,expires=NULL WHERE token=?", (order.token,)
        )
    return {"released": True}


@app.post("/tickets", summary="Confirmar compra simulada e emitir bilhete")
def confirm(order: Reservation):
    with transaction(True) as db:
        row = find(db, order)
        ticket = row["ticket"] or secrets.token_hex(6).upper()
        db.execute("UPDATE seats SET ticket=? WHERE token=?", (ticket, order.token))
        return {"seat": row["code"], "ticket": ticket, "price": row["price"]}
