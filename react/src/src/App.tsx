import { useCallback, useEffect, useRef, useState } from "react";
import { events, Studio, type Facts, type Greeting, type Tick } from "./mygo";
import Starfield from "./Starfield";
import Confetti, { type ConfettiHandle } from "./Confetti";

const LANGS = [
  { id: "en", label: "English" },
  { id: "ar", label: "العربية" },
  { id: "fr", label: "Français" },
  { id: "ja", label: "日本語" },
];

type Call = { name: string; ms: number };

export default function App() {
  const [name, setName] = useState("");
  const [lang, setLang] = useState("en");
  const [greeting, setGreeting] = useState<Greeting | null>(null);
  const [facts, setFacts] = useState<Facts | null>(null);
  const [tick, setTick] = useState<Tick | null>(null);
  const [call, setCall] = useState<Call | null>(null);
  const [toast, setToast] = useState<string | null>(null);
  const confetti = useRef<ConfettiHandle>(null);
  const toastTimer = useRef<number | undefined>(undefined);

  // Every call to Go is timed, so the footer can say what the typed bridge
  // actually costs on this machine rather than what it is supposed to cost.
  const greet = useCallback(async (who: string, inLang: string) => {
    const started = performance.now();
    const g = await Studio.greet(who, inLang);
    setGreeting(g);
    setCall({ name: "Studio.greet", ms: performance.now() - started });
  }, []);

  useEffect(() => {
    void greet(name, lang);
  }, [greet, name, lang]);

  useEffect(() => {
    Studio.facts().then(setFacts);
    // Go pushes the clock every second; the page never asks for it.
    events.clock.on(setTick);
  }, []);

  // The whole page mirrors when the greeting is Arabic: one attribute, and
  // every margin, flex direction and text alignment in the stylesheet flips.
  const dir = greeting?.dir ?? "ltr";
  useEffect(() => {
    document.documentElement.dir = dir;
    document.documentElement.lang = lang;
  }, [dir, lang]);

  async function sayHello() {
    const started = performance.now();
    const g = await Studio.sayHello(name, lang);
    setGreeting(g);
    setCall({ name: "Studio.sayHello", ms: performance.now() - started });
    confetti.current?.burst();
    setToast(`Hello, ${g.name}!`);
    window.clearTimeout(toastTimer.current);
    toastTimer.current = window.setTimeout(() => setToast(null), 2600);
  }

  return (
    <>
      <Starfield />
      <Confetti ref={confetti} />

      <div className="page">
        <header className="bar">
          <span className="kicker">
            <span className="dot" />
            REACT IN THE OS WEBVIEW
          </span>
          <span className="clock" dir="ltr">
            {tick ? `${tick.cairoTime} CAIRO` : "--:--:-- CAIRO"}
          </span>
        </header>

        <main className="hero">
          <h1 className="headline" dir="ltr">Hello, world.</h1>
          <h2 className="greeting" dir={dir}>
            {greeting?.text ?? "…"}
          </h2>

          <div className="card">
            <input
              className="field"
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder="Type your name"
              aria-label="Your name"
              autoComplete="off"
              autoFocus
            />
            <button className="primary" onClick={sayHello}>
              Say hello
            </button>
          </div>

          <div className="langs" role="radiogroup" aria-label="Language">
            {LANGS.map((l) => (
              <button
                key={l.id}
                role="radio"
                aria-checked={lang === l.id}
                className={lang === l.id ? "lang on" : "lang"}
                onClick={() => setLang(l.id)}
              >
                {l.label}
              </button>
            ))}
          </div>

          <div className="chips" dir="ltr">
            <span className="chip">{facts?.goVersion ?? "go"}</span>
            <span className="chip">MyGo {facts?.mygoVersion ?? ""}</span>
            <span className="chip">
              {facts ? `${facts.os} / ${facts.arch}` : "…"}
            </span>
            <span className="chip live">
              {tick ? `${tick.goroutines} goroutines` : "…"}
            </span>
            {greeting && greeting.said > 0 && (
              <span className="chip said">
                {greeting.said} hello{greeting.said === 1 ? "" : "s"} said
              </span>
            )}
          </div>

          <div className="rule" />
          <p className="caption" dir="ltr">
            React 19 and TypeScript in the webview the OS already has. The
            greeting, the clock and the facts come from Go through the typed
            client <code>mygo generate</code> wrote.
          </p>
        </main>

        <footer className="bar">
          <span className="note" dir="ltr">
            {call
              ? `${call.name} → ${call.ms.toFixed(2)} ms round trip`
              : "no call yet"}
          </span>
          <span className="note" dir="ltr">
            {facts ? `pid ${facts.pid}` : ""} ·{" "}
            {tick ? tick.cairoDate : ""}
          </span>
        </footer>
      </div>

      <div className={toast ? "toast on" : "toast"} role="status">
        {toast ?? ""}
      </div>
    </>
  );
}
