import { useQuery } from "@tanstack/react-query";

import { fetchPoemIdeas } from "@/api/poem";
import type { PoemTone } from "@/store/userPreferencesStore";

type ResolveToken = () => Promise<string | null>;

export const usePoemIdeasQuery = (tone: PoemTone, signedIn: boolean, resolveToken: ResolveToken) => {
  return useQuery({
    queryKey: ["poem-ideas", tone],
    enabled: signedIn,
    queryFn: async () => {
      const sessionToken = await resolveToken();
      if (!sessionToken) {
        throw new Error("You must be signed in to generate poem ideas.");
      }

      return fetchPoemIdeas(sessionToken);
    },
    staleTime: 30_000,
  });
};
