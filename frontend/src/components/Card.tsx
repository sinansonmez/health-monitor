import type { PropsWithChildren, ReactNode } from "react";

type CardProps = PropsWithChildren<{
  title?: string;
  eyebrow?: string;
  actions?: ReactNode;
  className?: string;
}>;

export function Card({ title, eyebrow, actions, className = "", children }: CardProps) {
  return (
    <section
      className={`rounded-[28px] border border-[color:var(--line)] bg-[color:var(--surface)] p-5 shadow-[0_20px_60px_rgba(25,22,17,0.06)] backdrop-blur ${className}`}
    >
      {(title || eyebrow || actions) && (
        <div className="mb-4 flex items-start justify-between gap-4">
          <div>
            {eyebrow ? <p className="text-xs font-semibold uppercase tracking-[0.22em] text-[color:var(--muted)]">{eyebrow}</p> : null}
            {title ? <h2 className="mt-1 text-xl font-semibold tracking-tight text-[color:var(--ink)]">{title}</h2> : null}
          </div>
          {actions}
        </div>
      )}
      {children}
    </section>
  );
}
