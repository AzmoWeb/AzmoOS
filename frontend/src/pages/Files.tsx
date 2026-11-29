import { useCallback, useEffect, useRef, useState, type DragEvent } from "react";
import { useSearchParams } from "react-router-dom";
import {
  Folder, File, FileImage, FileVideo, FileAudio, FileText, FileArchive, FileCode, Home, ChevronRight, MoreVertical, FolderPlus, FilePlus, Upload, Download,
  Eye, Pencil, Trash2, FolderInput, Film, Tv, Music, Image, HardDrive, ShieldAlert, LogOut, Database, Server, AlertTriangle, Inbox,
} from "lucide-react";
import { api, q } from "../api/client";
import type { FileEntry } from "../api/types";
import { usePoll } from "../hooks/usePoll";
import { useSession } from "../session";
import { useMenu, useUI } from "../components/overlay";
import { FileEditor } from "../components/FileEditor";
import { SudoDialog, type RootStatus } from "../components/SudoDialog";
import { Button, Card, Empty, Loading, PageHead, Progress } from "../components/ui";
import { ago, bytes } from "../lib/format";
import { t } from "../lib/i18n";

const ext = (n: string) => (n.includes(".") ? n.split(".").pop()!.toLowerCase() : "");
const TEXT_EXT = new Set(["txt", "md", "log", "conf", "cfg", "cnf", "ini", "env", "yml", "yaml", "json", "toml", "xml", "csv", "sh", "bash", "py", "js", "ts", "css", "html", "service", "timer", "rules", "list", "properties", "nginx", "php", "go", "sql", "lua"]);
const TEXT_NAMES = new Set(["hosts", "hostname", "fstab", "crontab", "passwd", "group", "sudoers", "resolv.conf", "dockerfile", "makefile", "readme", "license", "authorized_keys", "config", "interfaces", "motd", "profile", ".bashrc", ".profile", "environment"]);
const isText = (f: FileEntry) => !f.dir && (TEXT_EXT.has(ext(f.name)) || TEXT_NAMES.has(f.name.toLowerCase()) || (!ext(f.name) && f.size < 256 * 1024));

function FileIcon({ f }: { f: FileEntry }) {
  if (f.dir) return <Folder className="fi fi-dir" />;
  const e = ext(f.name);
  if (["jpg", "jpeg", "png", "gif", "webp", "heic", "svg"].includes(e)) return <FileImage className="fi fi-img" />;
  if (["mp4", "mkv", "avi", "mov", "webm"].includes(e)) return <FileVideo className="fi fi-vid" />;
  if (["mp3", "flac", "wav", "ogg", "m4a"].includes(e)) return <FileAudio className="fi fi-aud" />;
  if (["zip", "gz", "tar", "7z", "rar", "xz", "deb"].includes(e)) return <FileArchive className="fi" />;
  if (["sh", "py", "js", "ts", "go", "json", "yml", "yaml", "toml", "conf", "service", "ini", "env"].includes(e)) return <FileCode className="fi fi-code" />;
  if (["txt", "md", "pdf", "doc", "docx", "odt", "log"].includes(e)) return <FileText className="fi fi-doc" />;
  return <File className="fi" />;
}

const shortcuts = [
  { icon: <Film />, label: t("Films"), path: "/Media/Movies" },
  { icon: <Tv />, label: t("Séries"), path: "/Media/TV" },
  { icon: <Music />, label: t("Musique"), path: "/Media/Music" },
  { icon: <Image />, label: t("Photos"), path: "/Photos" },
  { icon: <FileText />, label: t("Documents"), path: "/Documents" },
  { icon: <Download />, label: t("Téléchargements"), path: "/Downloads" },
  { icon: <HardDrive />, label: t("Disques"), path: "/Disks" },
];
const systemShortcuts = ["/etc", "/home", "/opt", "/var/log", "/boot/firmware", "/root", "/DATA"];

function useCountdown(until: number) {
  const [now, setNow] = useState(() => Date.now() / 1000);
  useEffect(() => { const i = setInterval(() => setNow(Date.now() / 1000), 1000); return () => clearInterval(i); }, []);
  const left = Math.max(0, Math.round(until - now));
  return { left, label: `${Math.floor(left / 60)}:${String(left % 60).padStart(2, "0")}` };
}

function RootBanner({ status, onExit }: { status: RootStatus; onExit: () => void }) {
  const { left, label } = useCountdown(status.until);
  useEffect(() => { if (left === 0) onExit(); }, [left, onExit]);
  return (
    <div className="root-banner" role="status">
      <ShieldAlert />
      <div>
        <b>{t("Mode root actif")}</b>
        <span>{t("Tu peux lire et modifier tous les fichiers du système. Fin automatique dans {0}.", label)}</span>
      </div>
      <div className="spacer" />
      <Button size="sm" icon={<LogOut />} onClick={onExit}>{t("Quitter le mode root")}</Button>
    </div>
  );
}

export function Files() {
  const { status, can } = useSession();
  const { toast, confirm, prompt } = useUI();
  const menu = useMenu();
  const [params, setParams] = useSearchParams();
  const wantRoot = params.get("scope") === "root";
  const cur = params.get("p") || "/";
  const isAdmin = can("admin");
  const [root, setRoot] = useState<RootStatus | null>(null);
  const [sudo, setSudo] = useState(false);
  const [editing, setEditing] = useState<string | null>(null);
  const inRoot = wantRoot && !!root?.active;
  const scope = inRoot ? "&scope=root" : "";
  const go = (p: string, toRoot = inRoot) => setParams({ ...(toRoot ? { scope: "root" } : {}), ...(p === "/" ? {} : { p }) });

  const refreshRoot = useCallback(async () => {
    if (!isAdmin) return;
    try { setRoot(await api.get<RootStatus>("/api/files/root")); } catch { /* ignoré */ }
  }, [isAdmin]);
  useEffect(() => { void refreshRoot(); }, [refreshRoot]);
  useEffect(() => { if (wantRoot && root && !root.active) setSudo(true); }, [wantRoot, root]);

  const list = usePoll(() => (wantRoot && !root?.active ? Promise.resolve([] as FileEntry[]) : api.get<FileEntry[]>(`/api/files?path=${q(cur)}${scope}`)), 0, [cur, scope, wantRoot, root?.active]);
  const [drag, setDrag] = useState(false);
  const [upload, setUpload] = useState<{ name: string; pct: number } | null>(null);
  const input = useRef<HTMLInputElement>(null);
  const writable = inRoot || can("files.write");
  const parts = cur.split("/").filter(Boolean);

  useEffect(() => { setDrag(false); }, [cur]);

  const exitRoot = useCallback(async () => {
    try { await api.del("/api/files/root"); } catch { /* déjà expiré */ }
    setRoot((r) => (r ? { ...r, active: false, until: 0 } : r));
    setParams({});
    toast(t("Mode root désactivé"));
  }, [setParams, toast]);

  const doUpload = (files: FileList | File[]) => {
    const arr = [...files];
    if (!arr.length || !writable) return;
    const fd = new FormData();
    arr.forEach((f) => fd.append("files", f));
    const xhr = new XMLHttpRequest();
    xhr.open("POST", `/api/files/upload?path=${q(cur)}${scope}`);
    xhr.setRequestHeader("X-Requested-With", "AzmoOS");
    const label = arr.length > 1 ? t("{0} fichiers", arr.length) : arr[0].name;
    setUpload({ name: label, pct: 0 });
    xhr.upload.onprogress = (e) => e.lengthComputable && setUpload({ name: label, pct: (e.loaded / e.total) * 100 });
    xhr.onload = () => {
      setUpload(null);
      if (xhr.status < 300) { toast(t("{0} : envoyé", label), "good"); list.reload(); }
      else toast(JSON.parse(xhr.responseText || "{}").error ?? t("L'envoi a échoué"), "bad");
    };
    xhr.onerror = () => { setUpload(null); toast(t("L'envoi a été interrompu"), "bad"); };
    xhr.send(fd);
  };

  const op = async (name: string, body: object) => {
    try { await api.post(`/api/files/${name}?${scope.slice(1)}`, body); list.reload(); return true; } catch (e) { toast((e as Error).message, "bad"); return false; }
  };

  const openMenu = (el: HTMLElement, f: FileEntry) => {
    const dl = (inline: boolean) => `/api/files/download?path=${q(f.path)}${inline ? "&inline=1" : ""}${scope}`;
    menu.open(el, [
      ...(f.dir ? [{ label: t("Ouvrir"), icon: <Folder />, onClick: () => go(f.path) }] : [
        ...(writable ? [{ label: t("Modifier"), icon: <FileCode />, onClick: () => setEditing(f.path) }] : []),
        { label: t("Aperçu"), icon: <Eye />, onClick: () => window.open(dl(true), "_blank", "noopener") },
        { label: t("Télécharger"), icon: <Download />, onClick: () => { const a = document.createElement("a"); a.href = dl(false); a.click(); } },
      ]),
      ...(writable ? [
        { label: t("Renommer"), icon: <Pencil />, onClick: async () => { const n = await prompt({ title: t("Renommer"), label: t("Nouveau nom"), value: f.name, confirm: t("Renommer") }); if (n && n !== f.name) op("rename", { path: f.path, name: n }); } },
        { label: t("Déplacer vers…"), icon: <FolderInput />, onClick: async () => { const to = await prompt({ title: t("Déplacer « {0} »", f.name), label: t("Dossier de destination"), value: cur, confirm: t("Déplacer"), placeholder: "/Documents" }); if (to) op("move", { path: f.path, to }); } },
        "-" as const,
        { label: t("Supprimer"), icon: <Trash2 />, danger: true, onClick: async () => {
          if (await confirm({ title: t("Supprimer « {0} » ?", f.name), danger: true, confirm: t("Supprimer"), body: f.dir ? t("Le dossier et tout ce qu'il contient seront supprimés définitivement.") : t("Le fichier sera supprimé définitivement.") })) op("delete", { path: f.path });
        } },
      ] : []),
    ]);
  };

  const newFile = async () => {
    const n = await prompt({ title: t("Nouveau fichier"), label: t("Nom du fichier"), confirm: t("Créer"), placeholder: "notes.txt" });
    if (n && await op("touch", { path: cur, name: n })) setEditing((cur === "/" ? "" : cur) + "/" + n);
  };

  const onDrop = (e: DragEvent) => { e.preventDefault(); setDrag(false); doUpload(e.dataTransfer.files); };

  return (
    <>
      <PageHead title={t("Fichiers")}
        sub={inRoot ? t("Tout le système de fichiers du Pi, avec les droits root.") : t("Tout ce qui est stocké sur ton Pi, dans /DATA. Glisse-dépose des fichiers ici pour les envoyer.")}
        actions={writable && <>
          <Button icon={<FolderPlus />} onClick={async () => { const n = await prompt({ title: t("Nouveau dossier"), label: t("Nom du dossier"), confirm: t("Créer") }); if (n) op("mkdir", { path: cur, name: n }); }}>{t("Nouveau dossier")}</Button>
          <Button icon={<FilePlus />} onClick={newFile}>{t("Nouveau fichier")}</Button>
          <Button variant="primary" icon={<Upload />} onClick={() => input.current?.click()}>{t("Envoyer")}</Button>
          <input ref={input} type="file" multiple hidden onChange={(e) => { if (e.target.files) doUpload(e.target.files); e.target.value = ""; }} />
        </>} />

      {isAdmin && (
        <div className="tabs files-scope">
          <button className={`tab ${!wantRoot ? "active" : ""}`} onClick={() => setParams({})}><Database /> {t("Mes données (/DATA)")}</button>
          <button className={`tab ${wantRoot ? "active" : ""}`} onClick={() => (root?.active ? go("/", true) : setSudo(true))}><Server /> {t("Système (/) · root")}</button>
        </div>
      )}
      {inRoot && root && <RootBanner status={root} onExit={exitRoot} />}

      {cur === "/" && !wantRoot && (
        <div className="quick">
          {shortcuts.map((s) => <button key={s.path} onClick={() => go(s.path)}>{s.icon}{s.label}</button>)}
        </div>
      )}
      {cur === "/" && inRoot && (
        <div className="quick">
          {systemShortcuts.map((p) => <button key={p} onClick={() => go(p)}><Folder />{p}</button>)}
        </div>
      )}
      {upload && <Card flat><div className="row small" style={{ marginBottom: 8 }}><Upload size={16} /> {t("Envoi de")} <b>{upload.name}</b> <span className="spacer" />{upload.pct.toFixed(0)}%</div><Progress value={upload.pct} /></Card>}

      {wantRoot && !inRoot ? (
        <Card><Empty icon={<ShieldAlert />} title={t("Mode root verrouillé")} action={<Button variant="primary" onClick={() => setSudo(true)}>{t("Passer en root")}</Button>}>
          {t("Pour voir et modifier les fichiers du système, entre ton mot de passe (comme « sudo -i »).")}
        </Empty></Card>
      ) : (
        <div className={`card pad-0 ${drag ? "dropzone" : ""} ${inRoot ? "root-frame" : ""}`} style={{ marginTop: upload ? 14 : 0 }}
          onDragOver={(e) => { e.preventDefault(); if (writable) setDrag(true); }} onDragLeave={() => setDrag(false)} onDrop={onDrop}>
          <div className="crumbs files-crumbs">
            <button onClick={() => go("/")}>{inRoot ? <Server /> : <Home />} {inRoot ? "/" : "DATA"}</button>
            {parts.map((p, i) => (
              <span key={i} className="row" style={{ gap: 2 }}><ChevronRight size={14} className="muted" /><button onClick={() => go("/" + parts.slice(0, i + 1).join("/"))}>{p}</button></span>
            ))}
          </div>
          {list.error ? <Empty icon={<AlertTriangle />} title={t("Impossible d'ouvrir ce dossier")}>{list.error}</Empty> : !list.data ? <Loading /> : list.data.length === 0 ? (
            <Empty icon={<Inbox />} title={t("Ce dossier est vide")}>{writable ? t("Glisse des fichiers ici, ou utilise le bouton Envoyer.") : t("Il n'y a rien ici pour le moment.")}</Empty>
          ) : (
            <div className="table-wrap">
              <table className="table files-table">
                <thead><tr><th>{t("Nom")}</th><th className="hide-sm">{t("Taille")}</th><th className="hide-sm">{t("Modifié")}</th><th /></tr></thead>
                <tbody>
                  {list.data.map((f) => (
                    <tr key={f.path} className="clickable" onClick={(e) => {
                      const btn = (e.target as HTMLElement).closest(".icon-btn") as HTMLElement | null;
                      if (!btn && f.dir) return go(f.path);
                      if (!btn && writable && isText(f)) return setEditing(f.path);
                      openMenu(btn ?? (e.currentTarget as HTMLElement), f);
                    }}>
                      <td><div className="file-name"><FileIcon f={f} />{f.name}</div></td>
                      <td className="hide-sm muted">{f.dir ? "—" : bytes(f.size)}</td>
                      <td className="hide-sm muted">{ago(new Date(f.modTime).getTime() / 1000)}</td>
                      <td className="actions"><button className="icon-btn" aria-label={t("Actions")}><MoreVertical /></button></td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </div>
      )}
      {menu.node}
      {editing && <FileEditor path={editing} root={inRoot} onClose={() => setEditing(null)} onSaved={list.reload} />}
      {sudo && root && (
        <SudoDialog user={status.user!.username} totp={root.totp} minutes={root.minutes}
          onClose={() => { setSudo(false); if (wantRoot && !root.active) setParams({}); }}
          onUnlocked={(s) => { setRoot(s); setSudo(false); go("/", true); toast(t("Mode root activé pour {0} minutes", s.minutes), "good"); }} />
      )}
    </>
  );
}
