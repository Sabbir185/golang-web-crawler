import type { ReactNode } from "react";

type OptionRowProps = {
  title: string;
  detail: string;
  children: ReactNode;
};

export function OptionRow({ title, detail, children }: OptionRowProps) {
  return (
    <section className="grid gap-4 p-5 md:grid-cols-[15rem_minmax(0,1fr)] md:gap-10">
      <div>
        <h2 className="font-medium">{title}</h2>
        <p className="mt-1 text-sm text-muted">{detail}</p>
      </div>
      <div className="min-w-0">{children}</div>
    </section>
  );
}
