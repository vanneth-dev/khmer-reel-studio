import React from "react";
import {
  Atom,
  BarChart3,
  BookOpen,
  Bot,
  Box,
  Brain,
  Camera,
  Clapperboard,
  CloudSun,
  Cpu,
  Cuboid,
  Eye,
  FileText,
  Film,
  Flame,
  Gamepad2,
  Layers,
  Map as MapIcon,
  Mic,
  MonitorSmartphone,
  MoonStar,
  Orbit,
  PenTool,
  PieChart,
  Repeat,
  Scissors,
  Shapes,
  Smile,
  Sparkles,
  Sunrise,
  Terminal,
  Tv,
  type LucideIcon,
} from "lucide-react";
import type { VideoStyleOption } from "../../shared/types/studio";

const STYLE_ICON_MAP: Record<string, LucideIcon> = {
  R1: Bot,
  R2: CloudSun,
  R3: Shapes,
  R4: Box,
  R5: Atom,
  R6: Brain,
  R7: MonitorSmartphone,
  R8: Repeat,
  R9: Sparkles,
  R10: Clapperboard,
  R11: Gamepad2,
  R12: Cuboid,
  Y1: Sunrise,
  Y2: PieChart,
  Y3: PenTool,
  Y4: BarChart3,
  Y5: MoonStar,
  Y6: Cpu,
  Y7: Cuboid,
  Y8: Eye,
  Y9: Tv,
  Y10: MapIcon,
  Y11: Flame,
  Y12: Orbit,
  Y13: BookOpen,
  Y14: FileText,
  N1: Tv,
  N2: Flame,
  N3: Cpu,
  N4: FileText,
  N5: MapIcon,
  N6: BarChart3,
  T1: Smile,
  T2: Layers,
  T3: Terminal,
  T4: Camera,
  T5: Clapperboard,
  T6: Mic,
  T7: Scissors,
  T8: Clapperboard,
};

export function getStyleIcon(code: string): LucideIcon {
  return STYLE_ICON_MAP[code.toUpperCase()] ?? Film;
}

interface StyleThumbnailProps {
  style: VideoStyleOption;
  thumbnailUrl?: string;
  size?: "sm" | "lg";
}

export const StyleThumbnail: React.FC<StyleThumbnailProps> = ({
  style,
  thumbnailUrl,
  size = "sm",
}) => {
  const Icon = getStyleIcon(style.code);

  if (size === "lg") {
    return (
      <div
        className="relative w-full h-36 rounded-[3px] border border-[var(--studio-border)] overflow-hidden flex flex-col items-center justify-center gap-2"
        style={{
          background: `linear-gradient(135deg, ${style.accentColor}18 0%, #FFFFFF 55%, ${style.accentColor}12 100%)`,
        }}
      >
        <div
          className="h-12 w-12 rounded-[3px] border flex items-center justify-center bg-white"
          style={{
            borderColor: `${style.accentColor}66`,
            color: style.accentColor,
          }}
        >
          <Icon className="h-6 w-6" strokeWidth={1.8} />
        </div>
        <div className="flex items-center gap-1.5 text-[11px] font-medium text-[var(--studio-secondary)]">
          <span
            className="h-2 w-2 rounded-full"
            style={{ backgroundColor: style.accentColor }}
          />
          <span>
            Style {style.code} · {style.defaultFormat}
          </span>
        </div>
      </div>
    );
  }

  if (thumbnailUrl) {
    return (
      <div className="relative w-12 h-12 rounded-[2px] overflow-hidden border border-[var(--studio-border)] bg-[#0F172A] shrink-0">
        <img
          src={thumbnailUrl}
          alt={style.name}
          loading="lazy"
          className="w-full h-full object-cover"
        />
        <span
          className="absolute bottom-0.5 right-0.5 h-4 w-4 rounded-[2px] flex items-center justify-center bg-white/95 border"
          style={{
            borderColor: `${style.accentColor}80`,
            color: style.accentColor,
          }}
        >
          <Icon className="h-2.5 w-2.5" strokeWidth={2.2} />
        </span>
      </div>
    );
  }

  return (
    <div
      className="relative w-12 h-12 rounded-[2px] border flex flex-col items-center justify-center shrink-0"
      style={{
        backgroundColor: `${style.accentColor}14`,
        borderColor: `${style.accentColor}4D`,
        color: style.accentColor,
      }}
    >
      <Icon className="h-5 w-5" strokeWidth={1.9} />
      <span className="text-[9px] font-semibold leading-none mt-1 text-[var(--studio-secondary)]">
        {style.defaultFormat}
      </span>
    </div>
  );
};
