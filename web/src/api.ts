export type Catalog = {
  languages: Language[];
  pages: Pick<Page, "slug" | "title" | "unpublished">[];
  tags: string[];
  home: string;
};
export type Content = { format: "html" | "markdown"; source: string };
export type Page = Content & {
  unpublished: boolean;
  slug: string;
  title: string;
  language: string;
  languages: string[];
  defaultLanguage: string;
  tags: string[];
  version: number;
  versions: { version: number; publishedAt: string }[];
};

export async function api<T>(
  path: string,
  data?: unknown,
  method = "POST",
): Promise<T> {
  const response = await fetch(
    "/manage/api/" + path,
    data === undefined
      ? {}
      : {
          method,
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify(data),
        },
  );
  const result = await response.json().catch(() => null);
  if (!response.ok || !result) {
    throw new Error(
      result?.error ??
        "Request failed (" + response.status + "). Please try again.",
    );
  }
  return result;
}

export function readPage(slug: string, language: string, version?: number) {
  const query = new URLSearchParams({ language });
  if (version) query.set("version", String(version));
  return api<Page>("pages/" + slug + "?" + query);
}

export type Language = {
  name: string;
  code: string;
  enabled: boolean;
};

export async function catalog() {
  const [pages, languages] = await Promise.all([
    api<Omit<Catalog, "languages">>("pages"),
    api<Language[]>("languages"),
  ]);
  return { ...pages, languages };
}
