// Fonds d'écran du bureau Azmo OS : légers (aucune image à télécharger).
import { t } from "./i18n";

export interface Wallpaper {
  id: string;
  name: string;
  css: string;
  /** Fond clair : textes du bureau en foncé. */
  light?: boolean;
}

const dots = (c: string) => `radial-gradient(${c} 1px, transparent 1.2px) 0 0 / 24px 24px`;

// Fonds sobres : dégradés très légers, sans couleurs criardes.
export const wallpapers: Wallpaper[] = [
  { id: "azmo", name: t("Azmo"), css: "radial-gradient(90% 70% at 75% -15%, #1d335c88 0%, transparent 70%), linear-gradient(165deg, #151a23 0%, #0f1218 60%, #0b0d11 100%)" },
  { id: "graphite", name: t("Graphite"), css: "linear-gradient(180deg, #1a1d23 0%, #111318 100%)" },
  { id: "nuit", name: t("Nuit étoilée"), css: `${dots("#ffffff10")}, linear-gradient(180deg, #10131a 0%, #0b0d12 100%)` },
  { id: "ocean", name: t("Océan"), css: "radial-gradient(80% 60% at 20% 0%, #1b3f6066 0%, transparent 70%), linear-gradient(165deg, #10202f 0%, #0a131c 100%)" },
  { id: "foret", name: t("Forêt"), css: "radial-gradient(80% 60% at 80% 0%, #1f4a3a55 0%, transparent 70%), linear-gradient(165deg, #12211b 0%, #0a1310 100%)" },
  { id: "crepuscule", name: t("Crépuscule"), css: "radial-gradient(80% 60% at 50% 110%, #4a2f3a66 0%, transparent 70%), linear-gradient(170deg, #1d1a22 0%, #121016 100%)" },
  { id: "aube", name: t("Aube"), light: true, css: "linear-gradient(180deg, #f1f3f6 0%, #e4e8ed 100%)" },
  { id: "lagon", name: t("Lagon"), light: true, css: `${dots("#0f172a14")}, linear-gradient(170deg, #eaf0f6 0%, #dde5ee 100%)` },
];

export const wallpaperById = (id?: string) => wallpapers.find((w) => w.id === id);
