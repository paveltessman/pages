import { useFeedback } from "./feedback";
import { useEffect, useState } from "react";
import { Languages } from "lucide-react";
import { Library, useNavigation } from "./library";
import { api, type Catalog, type Language } from "./api";

export function LanguageManager({ site }: { site: Catalog }) {
  const [languages, setLanguages] = useState(site.languages);
  const [code, select] = useState(languages[0]?.code);
  const language = languages.find((l) => l.code === code);
  const [busy, setBusy] = useState(false);
  const [pages, setPages] = useState<Catalog["pages"] | null>();
  const { feedback, clear, setError, setNotice } = useFeedback();

  useNavigation(busy, setError);
  useEffect(() => {
    if (!language) return;
    let active = true;
    setPages(undefined);
    clear();
    api<Catalog["pages"]>("languages?language=" + language.code)
      .then((result) => {
        if (active) setPages(result);
      })
      .catch((e) => {
        if (active) {
          setPages(null);
          setError(e.message);
        }
      });
    return () => {
      active = false;
    };
  }, [code]);
  async function submit(form: HTMLFormElement) {
    if (!language) return;
    setBusy(true);
    clear();
    try {
      const enabled = new FormData(form).has("enabled");
      await api("languages/" + language.code, { enabled }, "PUT");
      setNotice(language.name + " settings saved.");
      setLanguages(
        languages.map((l) => (l.code === code ? { ...l, enabled } : l)),
      );
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setBusy(false);
    }
  }
  return (
    <>
      {feedback}
      <Library
        section="Languages"
        items={languages}
        match={(l, term) =>
          l.name.toLowerCase().includes(term) || l.code.includes(term)
        }
        render={(l) => (
          <button
            key={l.code}
            disabled={busy}
            aria-current={l.code === code ? "true" : undefined}
            onClick={() => select(l.code)}
          >
            <Languages />
            <span>{l.name}</span>
            <small>{l.enabled ? l.code : "Disabled"}</small>
          </button>
        )}
      />
      <main className="settings">
        {language && (
          <>
            <div className="row heading">
              <h1>
                {language.name} ({language.code})
              </h1>
            </div>
            <form
              key={code}
              onSubmit={(e) => {
                e.preventDefault();
                void submit(e.currentTarget);
              }}
            >
              <label className="tag-option">
                <input
                  type="checkbox"
                  name="enabled"
                  disabled={busy}
                  defaultChecked={language.enabled}
                />
                Enabled on the public site
              </label>
              <div className="untranslated-pages">
                <strong>
                  Pages to translate {pages && "(" + pages.length + ")"}
                </strong>
                {pages === undefined && <p>Loading pages…</p>}
                {pages?.map((p) => (
                  <a
                    key={p.slug}
                    href={"/manage/" + p.slug + "?translate=" + language.code}
                  >
                    {p.title || p.slug}
                  </a>
                ))}
                {pages?.length === 0 && (
                  <small>All pages are translated.</small>
                )}
              </div>
              <div className="actions">
                <button type="reset" disabled={busy}>
                  Reset
                </button>
                <button className="primary" disabled={busy}>
                  Save changes
                </button>
              </div>
            </form>
          </>
        )}
      </main>
    </>
  );
}
