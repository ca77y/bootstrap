import { useQueryClient } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { useAuth } from "@clerk/clerk-react";
import { Loader2Icon, RefreshCcwIcon } from "lucide-react";

import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { usePoemIdeasQuery } from "@/hooks/usePoemIdeasQuery";
import { cn } from "@/lib/utils";
import { poemTones, type PoemTone, useUserPreferencesStore } from "@/store/userPreferencesStore";

const toneLabels: Record<PoemTone, string> = {
  calm: "Calm",
  bold: "Bold",
  playful: "Playful",
};

export const ToolkitPage = () => {
  const { getToken, isSignedIn } = useAuth();
  const signedIn = isSignedIn === true;
  const selectedTone = useUserPreferencesStore((state) => state.selectedTone);
  const draftLine = useUserPreferencesStore((state) => state.draftLine);
  const setSelectedTone = useUserPreferencesStore((state) => state.setSelectedTone);
  const setDraftLine = useUserPreferencesStore((state) => state.setDraftLine);
  const clearDraftLine = useUserPreferencesStore((state) => state.clearDraftLine);
  const queryClient = useQueryClient();

  const poemIdeasQuery = usePoemIdeasQuery(selectedTone, signedIn, getToken);

  return (
    <section className="grid gap-6">
      <Card>
        <CardHeader>
          <CardTitle>State + Query Playground</CardTitle>
          <CardDescription>
            This page combines Zustand for local global state with TanStack Query for async data.
          </CardDescription>
        </CardHeader>
        <CardContent className="grid gap-4">
          <div className="flex flex-wrap gap-2">
            {poemTones.map((tone) => (
              <Button
                key={tone}
                variant={selectedTone === tone ? "default" : "outline"}
                size="sm"
                onClick={() => setSelectedTone(tone)}
              >
                {toneLabels[tone]}
              </Button>
            ))}
          </div>

          <div className="grid gap-2">
            <label className="text-sm font-medium text-slate-700" htmlFor="draft-line">
              Draft line (Zustand state)
            </label>
            <Input
              id="draft-line"
              placeholder="Write something a user might say..."
              value={draftLine}
              onChange={(event) => setDraftLine(event.target.value)}
            />
          </div>

          <div className="flex flex-wrap gap-2">
            <Button
              variant="secondary"
              size="sm"
              disabled={
                !signedIn ||
                poemIdeasQuery.isLoading ||
                poemIdeasQuery.isError ||
                (poemIdeasQuery.data?.lines.length ?? 0) === 0
              }
              onClick={() => setDraftLine(poemIdeasQuery.data?.lines[0] ?? "")}
            >
              Use Suggested Line
            </Button>
            <Button variant="ghost" size="sm" onClick={clearDraftLine}>
              Clear Draft
            </Button>
          </div>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>TanStack Query Result</CardTitle>
          <CardDescription>Data below is loaded with query key `poem-ideas/{selectedTone}`.</CardDescription>
        </CardHeader>
        <CardContent className="grid gap-4">
          <div className="flex flex-wrap gap-2">
            <Button
              variant="outline"
              size="sm"
              disabled={!signedIn || poemIdeasQuery.isFetching}
              onClick={() => {
                void poemIdeasQuery.refetch();
              }}
            >
              {poemIdeasQuery.isFetching ? (
                <Loader2Icon className="h-4 w-4 animate-spin" />
              ) : (
                <RefreshCcwIcon className="h-4 w-4" />
              )}
              Refresh
            </Button>

            <Button
              variant="ghost"
              size="sm"
              disabled={!signedIn}
              onClick={() => {
                void queryClient.invalidateQueries({ queryKey: ["poem-ideas"] });
              }}
            >
              Invalidate Cache
            </Button>
          </div>

          {!signedIn && <p className="text-sm text-slate-600">Sign in to load poem ideas from the backend.</p>}

          {signedIn && poemIdeasQuery.isLoading && <p className="text-sm text-slate-600">Loading ideas...</p>}

          {signedIn && poemIdeasQuery.isError && (
            <p className="rounded-md border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700">
              {(poemIdeasQuery.error as Error).message}
            </p>
          )}

          {signedIn && poemIdeasQuery.data && (
            <div className="grid gap-2">
              {poemIdeasQuery.data.lines.map((line) => (
                <button
                  key={line}
                  type="button"
                  className={cn(
                    "w-full rounded-md border border-slate-200 bg-white px-3 py-2 text-left text-sm text-slate-700",
                    "transition-colors hover:border-slate-300 hover:bg-slate-50",
                  )}
                  onClick={() => setDraftLine(line)}
                >
                  {line}
                </button>
              ))}
              <p className="text-xs text-slate-500">Generated: {new Date(poemIdeasQuery.data.generatedAt).toLocaleTimeString()}</p>
            </div>
          )}
        </CardContent>
      </Card>

      <div className="flex items-center justify-between rounded-lg border border-slate-200 bg-white px-4 py-3">
        <span className="text-sm text-slate-600">Route example powered by TanStack Router</span>
        <Button asChild variant="outline" size="sm">
          <Link to="/">Back to Home</Link>
        </Button>
      </div>
    </section>
  );
};
