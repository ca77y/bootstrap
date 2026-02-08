import { apiUrl, getJson } from "@/api/client";

export interface PoemIdeasResponse {
  lines: string[];
  generatedAt: string;
}

interface DataResponse<T> {
  data: T;
}

interface GetPoemResponse {
  poem: string;
}

const splitPoemIntoLines = (poem: string): string[] => {
  return poem
    .split(/\r?\n/)
    .map((line) => line.trim())
    .filter((line) => line.length > 0);
};

export const fetchPoemIdeas = async (sessionToken: string): Promise<PoemIdeasResponse> => {
  const response = await getJson<DataResponse<GetPoemResponse>>(apiUrl("/users/me/poem"), {
    method: "POST",
    headers: {
      Authorization: `Bearer ${sessionToken}`,
    },
  });

  const lines = splitPoemIntoLines(response.data.poem);
  return {
    lines,
    generatedAt: new Date().toISOString(),
  };
};
