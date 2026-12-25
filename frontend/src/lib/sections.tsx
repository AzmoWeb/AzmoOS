// Sections d'Azmo OS, présentées comme des « applications système » sur le bureau et dans le lanceur.
import type { ReactElement } from "react";
import {
  LayoutGrid, ShieldBan, Store, Boxes, FolderOpen, HardDrive, Wifi, ShieldCheck, Users, Archive, RefreshCw, ScrollText, Settings, TerminalSquare, Bell,
} from "lucide-react";
import type { Perm } from "../api/types";
import { t } from "./i18n";

export interface Section {
  to: string;
  label: string;
  icon: ReactElement;
  /** Couleur de la tuile. */
  colors: [string, string];
  perm?: Perm;
  /** Affichée directement sur le bureau. */
  desktop?: boolean;
}

export const sections: Section[] = [
  { to: "/files", label: t("Fichiers"), icon: <FolderOpen />, colors: ["#c9952f", "#c9952f"], perm: "files.read", desktop: true },
  { to: "/store", label: t("App Store"), icon: <Store />, colors: ["#3f7ee8", "#3f7ee8"], perm: "apps.manage", desktop: true },
  { to: "/terminal", label: t("Terminal"), icon: <TerminalSquare />, colors: ["#2a2f37", "#2a2f37"], perm: "admin", desktop: true },
  { to: "/settings", label: t("Réglages"), icon: <Settings />, colors: ["#575f6c", "#575f6c"], desktop: true },
  { to: "/apps", label: t("Mes applications"), icon: <LayoutGrid />, colors: ["#4a63d8", "#4a63d8"] },
  { to: "/containers", label: t("Conteneurs"), icon: <Boxes />, colors: ["#2c7fc4", "#2c7fc4"], perm: "apps.manage" },
  { to: "/storage", label: t("Disques & partages"), icon: <HardDrive />, colors: ["#2d936f", "#2d936f"], perm: "admin" },
  { to: "/network", label: t("Réseau"), icon: <Wifi />, colors: ["#278fa0", "#278fa0"], perm: "admin" },
  { to: "/security", label: t("Sécurité"), icon: <ShieldCheck />, colors: ["#36885f", "#36885f"], perm: "admin" },
  { to: "/users", label: t("Utilisateurs"), icon: <Users />, colors: ["#a4506f", "#a4506f"], perm: "admin" },
  { to: "/backups", label: t("Sauvegardes"), icon: <Archive />, colors: ["#b57c27", "#b57c27"], perm: "admin" },
  { to: "/notifications", label: t("Notifications"), icon: <Bell />, colors: ["#b75a45", "#b75a45"], perm: "admin" },
  { to: "/adblock", label: t("Anti-pub"), icon: <ShieldBan />, colors: ["#b0473f", "#b0473f"], perm: "admin" },
  { to: "/updates", label: t("Mises à jour"), icon: <RefreshCw />, colors: ["#4d5fc4", "#4d5fc4"], perm: "admin" },
  { to: "/activity", label: t("Journal"), icon: <ScrollText />, colors: ["#626a78", "#626a78"], perm: "admin" },
];

export const sectionFor = (path: string) => sections.find((s) => path === s.to || path.startsWith(s.to + "/"));

/** Tuile d'icône (couleur unie) pour une section. */
export function SectionTile({ s, size = 64 }: { s: Section; size?: number }) {
  return (
    <div className="sys-tile" style={{ width: size, height: size, borderRadius: size * 0.22, background: s.colors[0] }}>
      <span style={{ width: size * 0.48, height: size * 0.48 }}>{s.icon}</span>
    </div>
  );
}
