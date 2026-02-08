import { Link } from "@tanstack/react-router";
import { SignInButton, SignedIn, SignedOut, UserButton } from "@clerk/clerk-react";

import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { JButton } from "@/components/jui/JButton";

export const HomePage = () => {
  return (
    <section className="grid gap-6">
      <Card>
        <CardHeader>
          <p className="text-xs font-semibold uppercase tracking-[0.12em] text-blue-700">Bootstrap Client</p>
          <CardTitle className="text-3xl">Frontend Skeleton</CardTitle>
          <CardDescription>
            Clerk auth is wired, and the toolkit route shows TanStack Query + Router + Zustand + shadcn + Tailwind together.
          </CardDescription>
        </CardHeader>
        <CardContent className="grid gap-4">
          <div className="flex flex-wrap items-center gap-3">
            <SignedOut>
              <SignInButton mode="modal">
                <JButton>Sign In</JButton>
              </SignInButton>
            </SignedOut>

            <SignedIn>
              <div className="flex items-center gap-3 rounded border-2 border-slate-900 bg-white px-3 py-2 shadow-[2px_2px_0_#0f172a]">
                <UserButton />
                <span className="text-sm font-bold uppercase tracking-wide text-slate-900">Signed In</span>
              </div>
            </SignedIn>
          </div>

          <div className="flex flex-wrap gap-3">
            <Button asChild>
              <Link to="/toolkit">Open Toolkit Examples</Link>
            </Button>
            <Button asChild variant="outline">
              <a href="https://ui.shadcn.com" rel="noreferrer" target="_blank">
                shadcn Docs
              </a>
            </Button>
          </div>
        </CardContent>
      </Card>
    </section>
  );
};
