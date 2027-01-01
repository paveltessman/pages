import { useEffect, useRef, useState, type ReactNode } from "react";
import { api, type Catalog, type Language } from "./api";

export function LanguageManager({
  site,
  children,
}: {
  site: Catalog;
  children: ReactNode;
}) {
  const [languages, setLanguages] = useState(site.languages);
  const [editing, setEditing] = useState<Language>();
  return (
    <>
      <div className="toolbar row">
        <h1>Languages</h1>
        {children}
      </div>
      {languages.map((l) => (
        <section key={l.code}>
          <div className="row">
            <strong>
              {l.name} <small>({l.code})</small>
            </strong>
            <div className="actions">
              {!l.enabled && <small>Disabled</small>}
              <button onClick={() => setEditing(l)}>Edit</button>
            </div>
          </div>
        </section>
      ))}
      {editing !== undefined && (
        <LanguageDialog
          language={editing}
          close={() => setEditing(undefined)}
          saved={(l) => {
            setLanguages(
              languages.map((item) => (item.code === l.code ? l : item)),
            );
            setEditing(undefined);
          }}
        />
      )}
    </>
  );
}

function LanguageDialog({
  language,
  close,
  saved,
}: {
  language: Language;
  close: () => void;
  saved: (l: Language) => void;
}) {
  const dialog = useRef<HTMLDialogElement>(null);
  const [pages, setPages] = useState<Catalog["pages"]>();
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  useEffect(() => {
    dialog.current?.showModal();
    api<Catalog["pages"]>("languages?language=" + language.code)
      .then(setPages)
      .catch((e) => setError(e.message));
  }, [language]);
  async function submit(form: HTMLFormElement) {
    setBusy(true);
    setError("");
    try {
      const enabled = new FormData(form).has("enabled");
      await api("languages/" + language.code, { enabled }, "PUT");
      saved({ ...language, enabled });
    } catch (e) {
      setError((e as Error).message);
      setBusy(false);
    }
  }
  return (
    <dialog
      ref={dialog}
      aria-labelledby="language-title"
      onCancel={(e) => {
        if (busy) e.preventDefault();
      }}
      onClose={close}
    >
      <form
        onSubmit={(e) => {
          e.preventDefault();
          void submit(e.currentTarget);
        }}
      >
        <h2 id="language-title">
          {language.name} ({language.code})
        </h2>
        <label className="tag-option">
          <input
            type="checkbox"
            name="enabled"
            defaultChecked={language.enabled}
          />
          Enabled on the public site
        </label>
        <div className="untranslated-pages">
          <strong>
            Pages to translate {pages && "(" + pages.length + ")"}
          </strong>
          {!pages && !error && <p>Loading pages…</p>}
          {pages?.map((p) => (
            <a
              key={p.slug}
              href={"/manage/" + p.slug + "?translate=" + language.code}
            >
              {p.title || p.slug}
            </a>
          ))}
          {pages?.length === 0 && <small>All pages are translated.</small>}
        </div>
        {error && <p role="alert">{error}</p>}
        <div className="actions">
          <button type="button" disabled={busy} onClick={close}>
            Cancel
          </button>
          <button className="primary" disabled={busy}>
            Save changes
          </button>
        </div>
      </form>
    </dialog>
  );
}
