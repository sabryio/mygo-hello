import { forwardRef, useEffect, useImperativeHandle, useRef } from "react";

type Piece = {
  x: number;
  y: number;
  vx: number;
  vy: number;
  rot: number;
  spin: number;
  size: number;
  life: number;
  ttl: number;
  color: string;
  round: boolean;
};

export type ConfettiHandle = { burst: () => void };

const COLORS = ["#8b9dff", "#c084fc", "#5eead4", "#fbbf24", "#fb7185", "#f2f5ff"];

// Confetti is a canvas over the whole page that throws pieces when the
// button is pressed: the physics and the paint are the page's own, so the
// pieces keep flying over React's DOM without re-rendering anything.
const Confetti = forwardRef<ConfettiHandle>(function Confetti(_props, ref) {
  const canvas = useRef<HTMLCanvasElement>(null);
  const pieces = useRef<Piece[]>([]);
  const raf = useRef(0);
  const last = useRef(0);

  useImperativeHandle(ref, () => ({
    burst() {
      const cx = window.innerWidth / 2;
      const cy = window.innerHeight * 0.46;
      for (let i = 0; i < 170; i++) {
        const angle = Math.random() * Math.PI * 2;
        const speed = 170 + Math.random() * 690;
        const ttl = 1.6 + Math.random() * 1.6;
        pieces.current.push({
          x: cx + (Math.random() * 60 - 30),
          y: cy + (Math.random() * 40 - 20),
          vx: Math.cos(angle) * speed,
          vy: Math.sin(angle) * speed - 220,
          rot: Math.random() * Math.PI,
          spin: Math.random() * 10 - 5,
          size: 6 + Math.random() * 11,
          life: ttl,
          ttl,
          color: COLORS[Math.floor(Math.random() * COLORS.length)]!,
          round: Math.random() < 0.28,
        });
      }
      if (pieces.current.length > 1400) {
        pieces.current = pieces.current.slice(-1400);
      }
    },
  }));

  useEffect(() => {
    const el = canvas.current;
    if (!el) return;
    const ctx = el.getContext("2d");
    if (!ctx) return;

    let width = 0;
    let height = 0;
    const resize = () => {
      const dpr = Math.min(window.devicePixelRatio || 1, 2);
      width = window.innerWidth;
      height = window.innerHeight;
      el.width = Math.round(width * dpr);
      el.height = Math.round(height * dpr);
      el.style.width = `${width}px`;
      el.style.height = `${height}px`;
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    };

    const frame = (now: number) => {
      const dt = last.current ? Math.min((now - last.current) / 1000, 0.1) : 0;
      last.current = now;
      ctx.clearRect(0, 0, width, height);
      const live: Piece[] = [];
      for (const p of pieces.current) {
        p.vy += 900 * dt;
        p.vx *= 1 - 0.9 * dt;
        p.x += p.vx * dt;
        p.y += p.vy * dt;
        p.rot += p.spin * dt;
        p.life -= dt;
        if (p.life <= 0 || p.y > height + 80) continue;
        live.push(p);
        ctx.save();
        ctx.globalAlpha = Math.min(p.life / p.ttl, 1) * 0.92;
        ctx.fillStyle = p.color;
        ctx.translate(p.x, p.y);
        ctx.rotate(p.rot);
        if (p.round) {
          ctx.beginPath();
          ctx.arc(0, 0, p.size * 0.42, 0, Math.PI * 2);
          ctx.fill();
        } else {
          ctx.fillRect(-p.size / 2, -p.size * 0.26, p.size, p.size * 0.52);
        }
        ctx.restore();
      }
      pieces.current = live;
      if (live.length === 0) last.current = 0;
      raf.current = requestAnimationFrame(frame);
    };

    resize();
    raf.current = requestAnimationFrame(frame);
    window.addEventListener("resize", resize);
    return () => {
      cancelAnimationFrame(raf.current);
      window.removeEventListener("resize", resize);
    };
  }, []);

  return <canvas ref={canvas} className="confetti" aria-hidden="true" />;
});

export default Confetti;
