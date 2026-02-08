import { Link, Outlet } from "@tanstack/react-router";

import { cn } from "@/lib/utils";

const baseNavClass =
  "rounded-md px-3 py-1.5 text-sm font-medium text-slate-600 transition-colors hover:bg-slate-100 hover:text-slate-900";

const activeNavClass = cn(baseNavClass, "bg-slate-900 text-white hover:bg-slate-900 hover:text-white");

export const AppLayout = () => {
  return (
    <div className="min-h-screen">
      <header className="sticky top-0 z-20 border-b border-slate-200/70 bg-white/80 backdrop-blur">
        <div className="mx-auto flex w-full max-w-5xl items-center justify-between px-4 py-3">
          <p className="text-sm font-bold uppercase tracking-[0.12em] text-slate-700">Bootstrap</p>
          <nav className="flex items-center gap-2">
            <Link to="/" className={baseNavClass} activeProps={{ className: activeNavClass }}>
              Home
            </Link>
            <Link to="/toolkit" className={baseNavClass} activeProps={{ className: activeNavClass }}>
              Toolkit
            </Link>
          </nav>
        </div>
      </header>

      <main className="mx-auto w-full max-w-5xl px-4 py-8">
        <Outlet />
      </main>
    </div>
  );
};
