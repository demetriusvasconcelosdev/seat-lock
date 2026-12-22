import { useEffect, useState } from "react";
import { money, request } from "../api";
type Seat = { code: string; state: string; price: number };
type Hold = { token: string; expires: number; seat: string };
type Ticket = { ticket: string; seat: string; price: number };
export default function BoxOffice() {
  const [seats, setSeats] = useState<Seat[]>([]),
    [hold, reserve] = useState<Hold>(),
    [ticket, issue] = useState<Ticket>(),
    [now, tick] = useState(0),
    [error, fail] = useState(""),
    [busy, lock] = useState(false);
  async function refresh() {
    try {
      setSeats(await request<Seat[]>("/seats"));
    } catch (e) {
      fail(String(e));
    }
  }
  useEffect(() => {
    refresh();
    const id = setInterval(refresh, 7000),
      clock = setInterval(() => tick(Math.floor(Date.now() / 1000)), 1000);
    return () => {
      clearInterval(clock);
      clearInterval(id);
    };
  }, []);
  useEffect(() => {
    if (hold && !ticket && now >= hold.expires && !busy) {
      reserve(undefined);
      refresh();
    }
  }, [now, hold, ticket, busy]);
  async function act(path: string, seat?: string) {
    lock(true);
    fail("");
    try {
      if (seat) {
        tick(Math.floor(Date.now() / 1000));
        reserve(await request<Hold>(path, { seat }));
      } else if (path === "/tickets") {
        issue(await request<Ticket>(path, { token: hold?.token }));
      } else {
        if (!ticket) await request(path, { token: hold?.token });
        issue(undefined);
        reserve(undefined);
      }
    } catch (e) {
      fail(String(e));
    } finally {
      await refresh();
      lock(false);
    }
  }
  const seconds = Math.max(0, (hold?.expires || 0) - now);
  return (
    <main>
      <nav>
        <strong>✳ plateia</strong>
        <a href="/docs">Swagger UI ↗</a>
      </nav>
      <header>
        <div>
          <small>Teatro Horizonte / Sala 01</small>
          <h1>Noite de jazz</h1>
          <p>Sábado · 20h30 / Sessão única / 40 lugares</p>
        </div>
      </header>
      <div className="grid">
        <section>
          <div className="stage">PALCO</div>
          <div id="map">
            {seats.map((x) => (
              <button
                key={x.code}
                data-seat={x.code}
                className={x.state + (hold?.seat === x.code ? " mine" : "")}
                disabled={busy || !!hold || x.state !== "livre"}
                title={x.code + " · " + x.state}
                onClick={() => act("/holds", x.code)}
              >
                {x.state === "vendido"
                  ? "×"
                  : x.state === "reservado"
                    ? "◐"
                    : x.code}
              </button>
            ))}
          </div>
          <div className="row">
            <span>○ Livre</span>
            <span>◐ Reservado</span>
            <span>× Vendido</span>
          </div>
        </section>
        <div className="stack">
          <aside id="order">
            {ticket ? (
              <>
                <small>03 / Ingresso emitido</small>
                <h2>Poltrona {ticket.seat}</h2>
                <p>Noite de jazz · 20h30</p>
                <code>{ticket.ticket}</code>
                <button id="again" onClick={() => act("")}>
                  Escolher outro lugar
                </button>
              </>
            ) : hold ? (
              <>
                <small>
                  02 / Reserva · {Math.floor(seconds / 60)}:
                  {String(seconds % 60).padStart(2, "0")}
                </small>
                <h2>Poltrona {hold.seat}</h2>
                <p>
                  Total ·{" "}
                  {money(seats.find((x) => x.code === hold.seat)!.price)}
                </p>
                <button
                  disabled={busy}
                  id="confirm"
                  onClick={() => act("/tickets")}
                >
                  Confirmar compra
                </button>
                <button
                  disabled={busy}
                  className="alt"
                  id="cancel"
                  onClick={() => act("/release")}
                >
                  Liberar poltrona
                </button>
              </>
            ) : (
              <>
                <small>01 / Escolha</small>
                <h2>Onde você quer sentar?</h2>
                <p>Selecione uma poltrona para reservar por três minutos.</p>
              </>
            )}
          </aside>
          <section>
            <h3>Inteira · por pessoa</h3>
            <article>
              Fileiras A e B<b>{money(seats[0]?.price || 0)}</b>
            </article>
            <article>
              Fileiras C a E<b>{money(seats[16]?.price || 0)}</b>
            </article>
          </section>
        </div>
      </div>
      <footer>Bilheteria de demonstração · Compra simulada</footer>
      <div id="problem" role="alert">
        {error}
      </div>
    </main>
  );
}
