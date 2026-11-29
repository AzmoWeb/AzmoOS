// Éditeur de texte du gestionnaire de fichiers (fichiers de configuration, scripts, notes…).
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { createPortal } from "react-dom";
import { Save, X, ShieldAlert, RotateCcw } from "lucide-react";
import { api, q } from "../api/client";
import { useUI } from "./overlay";
import { Button, Loading } from "./ui";
import { bytes } from "../lib/format";
import { t } from "../lib/i18n";

interface TextFile { path: string; content: string; size: number; modTime: string; mode: string }

export function FileEditor({ path, root, onClose, onSaved }: { path: string; root: boolean; onClose: () => void; onSaved?: () => void }) {
  const { toast, confirm } = useUI();
  const scope = root ? "&scope=root" : "";
  const [file, setFile] = useState<TextFile | null>(null);
  const [text, setText] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);
  const area = useRef<HTMLTextAreaElement>(null);
  const gutter = useRef<HTMLDivElement>(null);
  const dirty = file !== null && text !== file.content;

  const load = useCallback(async () => {
    try {
      const f = await api.get<TextFile>(`/api/files/text?path=${q(path)}${scope}`);
      setFile(f); setText(f.content); setError(null);
    } catch (e) { setError((e as Error).message); }
  }, [path, scope]);
  useEffect(() => { void load(); }, [load]);

  const save = useCallback(async () => {
    if (!file || saving) return;
    setSaving(true);
    try {
      const f = await api.put<TextFile>(`/api/files/text?${scope.slice(1)}`, { path: file.path, content: text, modTime: file.modTime });
      setFile(f);
      toast(t("Fichier enregistré"), "good");
      onSaved?.();
    } catch (e) { toast((e as Error).message, "bad"); }
    finally { setSaving(false); }
  }, [file, saving, scope, text, toast, onSaved]);

  const close = useCallback(async () => {
    if (dirty && !(await confirm({ title: t("Quitter sans enregistrer ?"), confirm: t("Quitter"), danger: true, body: t("Tes modifications seront perdues.") }))) return;
    onClose();
  }, [dirty, confirm, onClose]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "s") { e.preventDefault(); void save(); }
      if (e.key === "Escape") { e.preventDefault(); void close(); }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [save, close]);
  useEffect(() => {
    if (!dirty) return;
    const warn = (e: BeforeUnloadEvent) => e.preventDefault();
    window.addEventListener("beforeunload", warn);
    return () => window.removeEventListener("beforeunload", warn);
  }, [dirty]);

  const lines = useMemo(() => text.split("\n").length, [text]);
  const onTab = (e: React.KeyboardEvent<HTMLTextAreaElement>) => {
    if (e.key !== "Tab") return;
    e.preventDefault();
    const el = e.currentTarget, a = el.selectionStart, b = el.selectionEnd;
    const next = text.slice(0, a) + "  " + text.slice(b);
    setText(next);
    requestAnimationFrame(() => { el.selectionStart = el.selectionEnd = a + 2; });
  };

  return createPortal(
    <div className="overlay editor-overlay">
      <div className="editor" role="dialog" aria-modal="true" aria-label={t("Éditeur")}>
        <header className="editor-head">
          <div className="editor-path">
            {root && <span className="root-tag"><ShieldAlert /> root</span>}
            <span className="mono">{path}</span>
            {dirty && <span className="editor-dirty" title={t("Modifications non enregistrées")} />}
          </div>
          <div className="spacer" />
          {file && <span className="small muted hide-sm">{bytes(file.size)} · {file.mode} · {t("{0} lignes", lines)}</span>}
          <Button size="sm" variant="ghost" icon={<RotateCcw />} disabled={!dirty} onClick={() => file && setText(file.content)}>{t("Annuler les modifications")}</Button>
          <Button size="sm" variant="primary" icon={<Save />} loading={saving} disabled={!dirty} onClick={save}>{t("Enregistrer")}</Button>
          <button className="icon-btn" aria-label={t("Fermer")} onClick={close}><X /></button>
        </header>
        {root && (
          <div className="editor-warn"><ShieldAlert /> {t("Tu modifies un fichier du système en tant que root. Une erreur dans un fichier de configuration peut empêcher un service, ou le Pi, de démarrer.")}</div>
        )}
        {error ? <div className="editor-error"><b>{t("Impossible d'ouvrir ce fichier")}</b><p>{error}</p></div>
          : !file ? <Loading /> : (
            <div className="editor-body">
              <div className="editor-gutter" ref={gutter} aria-hidden>
                {Array.from({ length: lines }, (_, i) => <div key={i}>{i + 1}</div>)}
              </div>
              <textarea ref={area} className="editor-area" value={text} spellCheck={false} autoFocus wrap="off"
                onChange={(e) => setText(e.target.value)} onKeyDown={onTab}
                onScroll={(e) => { if (gutter.current) gutter.current.scrollTop = e.currentTarget.scrollTop; }} />
            </div>
          )}
        <footer className="editor-foot small muted">
          <span>{t("Ctrl+S pour enregistrer · Échap pour fermer")}</span>
        </footer>
      </div>
    </div>,
    document.body,
  );
}
