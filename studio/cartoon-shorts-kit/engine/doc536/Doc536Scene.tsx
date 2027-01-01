import React from "react";
import {
  AbsoluteFill,
  Img,
  Sequence,
  interpolate,
  spring,
  staticFile,
  useCurrentFrame,
  useVideoConfig,
} from "remotion";
import {
  BEATS,
  FPS,
  TOTAL_FRAMES,
  type BeatDef,
  type HeadlineItem,
  type LabelItem,
  type NotebookItem,
  type PhotoItem,
  type StringItem,
} from "./beats";
import { AnimatedLeadChart, AnimatedTempChart } from "./ArchivalCharts";

const FONT_KH = "'KantumruyPro', 'Inter', sans-serif";
const FONT_EN = "'Inter', 'KantumruyPro', sans-serif";

const fontCSS = `
@font-face {
  font-family: 'KantumruyPro';
  src: url('${staticFile("go-course/fonts/KantumruyPro-Bold.ttf")}') format('truetype');
  font-weight: 700;
  font-style: normal;
}
@font-face {
  font-family: 'Inter';
  src: url('${staticFile("go-course/fonts/Inter-Variable.ttf")}') format('truetype');
  font-weight: 100 900;
  font-style: normal;
}
`;

// ==========================================================
// SUB-COMPONENTS (Kaz Documentary Archival Evidence Board)
// ==========================================================

const LabelStrip: React.FC<{ item: LabelItem }> = ({ item }) => {
  const frame = useCurrentFrame();
  const { fps } = useVideoConfig();
  const delay = item.delay ?? 0;

  const prog = item.staticEntry
    ? 1
    : spring({
        fps,
        frame: Math.max(0, frame - delay),
        config: { damping: 18, stiffness: 130, mass: 0.7 },
      });

  const translateY = interpolate(prog, [0, 1], [16, 0]);
  const scale = interpolate(prog, [0, 1], [0.92, 1]);

  return (
    <div
      style={{
        position: "absolute",
        left: item.x,
        top: item.y,
        transform: `translate(-50%, -50%) translateY(${translateY}px) scale(${scale})`,
        opacity: prog,
        backgroundColor: "rgba(12, 16, 18, 0.94)",
        color: "#F2EEE2",
        fontFamily: FONT_KH,
        fontSize: item.size ?? 26,
        fontWeight: 700,
        padding: "9px 22px",
        whiteSpace: "nowrap",
        border: "1px solid rgba(255, 255, 255, 0.14)",
        boxShadow: "0 10px 26px rgba(0, 0, 0, 0.65)",
        zIndex: 30,
      }}
    >
      {item.text}
    </div>
  );
};

const ArchivalPhotoCard: React.FC<{ item: PhotoItem }> = ({ item }) => {
  const frame = useCurrentFrame();
  const { fps } = useVideoConfig();
  const delay = item.delay ?? 0;
  const border = item.border ?? 22;

  const enter = item.staticEntry
    ? 1
    : spring({
        fps,
        frame: Math.max(0, frame - delay),
        config: { damping: 16, stiffness: 86, mass: 0.95 },
      });

  // Gentle organic breathing float so photos feel alive on the desk
  const floatY = Math.sin((frame + delay) * 0.028) * 3.5;
  const translateY = interpolate(enter, [0, 1], [75, 0]) + floatY;
  const rotStart = item.angle + (item.angle >= 0 ? 4.5 : -4.5);
  const rot = interpolate(enter, [0, 1], [rotStart, item.angle]);
  const scale = interpolate(enter, [0, 1], [0.92, 1]);

  // Label strip reveal
  const lblProg = item.staticEntry
    ? 1
    : spring({
        fps,
        frame: Math.max(0, frame - delay - 7),
        config: { damping: 18, stiffness: 120 },
      });

  // Crimson rubber stamp spring-slam!
  const stampProg = item.stamp
    ? spring({
        fps,
        frame: Math.max(0, frame - delay - 10),
        config: { damping: 11, stiffness: 180, mass: 0.7 },
      })
    : 0;
  const stampScale = interpolate(stampProg, [0, 1], [2.15, 1]);

  return (
    <>
      <div
        style={{
          position: "absolute",
          left: item.x,
          top: item.y,
          width: item.w + border * 2,
          height: item.h + border * 2,
          padding: border,
          backgroundColor: "#EFE8D5",
          transform: `translate(-50%, -50%) translateY(${translateY}px) rotate(${rot}deg) scale(${scale})`,
          opacity: enter,
          boxShadow:
            "0 30px 68px rgba(0, 0, 0, 0.74), 0 10px 22px rgba(0, 0, 0, 0.48)",
          border: "1px solid rgba(185, 175, 152, 0.75)",
          boxSizing: "border-box",
          zIndex: 15,
        }}
      >
        <div
          style={{
            position: "relative",
            width: "100%",
            height: "100%",
            overflow: "hidden",
            border: "1.5px solid rgba(150, 140, 118, 0.65)",
            backgroundColor: "#141A1C",
          }}
        >
          <Img
            src={staticFile(`doc536/${item.src}`)}
            style={{
              width: "100%",
              height: "100%",
              objectFit: "cover",
              filter:
                item.vintage === false
                  ? "none"
                  : "contrast(1.07) saturate(0.88) sepia(0.08)",
            }}
          />

          {/* Distressed Crimson Rubber Stamp */}
          {item.stamp && (
            <div
              style={{
                position: "absolute",
                inset: 0,
                display: "flex",
                alignItems: "center",
                justifyContent: "center",
                pointerEvents: "none",
              }}
            >
              <div
                style={{
                  transform: `rotate(-11deg) scale(${stampScale})`,
                  opacity: Math.min(1, stampProg * 1.4),
                  color: "rgba(210, 32, 32, 0.92)",
                  fontFamily: FONT_KH,
                  fontSize: item.w > 700 ? 64 : 50,
                  fontWeight: 800,
                  padding: "12px 34px",
                  border: "7px solid rgba(210, 32, 32, 0.9)",
                  borderRadius: 10,
                  boxShadow:
                    "inset 0 0 0 3px rgba(210, 32, 32, 0.55), 0 4px 18px rgba(0,0,0,0.45)",
                  backgroundColor: "rgba(239, 232, 213, 0.14)",
                  textShadow: "0 2px 6px rgba(0,0,0,0.28)",
                  whiteSpace: "nowrap",
                }}
              >
                {item.stamp}
              </div>
            </div>
          )}
        </div>
      </div>

      {/* Compact Black Typewriter Label Strips */}
      {item.labelTop && (
        <div
          style={{
            position: "absolute",
            left: item.x,
            top: item.y - item.h / 2 - border - 26,
            transform: `translate(-50%, -50%) translateY(${interpolate(lblProg, [0, 1], [14, 0])}px)`,
            opacity: lblProg,
            backgroundColor: "rgba(12, 16, 18, 0.94)",
            color: "#F2EEE2",
            fontFamily: FONT_KH,
            fontSize: 25,
            fontWeight: 700,
            padding: "8px 22px",
            whiteSpace: "nowrap",
            border: "1px solid rgba(255,255,255,0.14)",
            boxShadow: "0 8px 22px rgba(0,0,0,0.65)",
            zIndex: 28,
          }}
        >
          {item.labelTop}
        </div>
      )}

      {item.labelBot && (
        <div
          style={{
            position: "absolute",
            left: item.x,
            top: item.y + item.h / 2 + border + 28,
            transform: `translate(-50%, -50%) translateY(${interpolate(lblProg, [0, 1], [14, 0])}px)`,
            opacity: lblProg,
            backgroundColor: "rgba(12, 16, 18, 0.94)",
            color: "#F2EEE2",
            fontFamily: FONT_KH,
            fontSize: 25,
            fontWeight: 700,
            padding: "8px 22px",
            whiteSpace: "nowrap",
            border: "1px solid rgba(255,255,255,0.14)",
            boxShadow: "0 8px 22px rgba(0,0,0,0.65)",
            zIndex: 28,
          }}
        >
          {item.labelBot}
        </div>
      )}
    </>
  );
};

const NotebookPaperCard: React.FC<{ item: NotebookItem }> = ({ item }) => {
  const frame = useCurrentFrame();
  const { fps } = useVideoConfig();
  const delay = item.delay ?? 0;

  const enter = item.staticEntry
    ? 1
    : spring({
        fps,
        frame: Math.max(0, frame - delay),
        config: { damping: 16, stiffness: 88, mass: 0.9 },
      });

  const floatY = Math.sin((frame + delay + 20) * 0.026) * 2.8;
  const translateX = interpolate(enter, [0, 1], [90, 0]);
  const rot = interpolate(enter, [0, 1], [item.angle + 3, item.angle]);

  // Dashed red investigation diagram at bottom of notebook
  const diagProg = item.redDiagram
    ? interpolate(frame, [delay + 12, delay + 42], [0, 1], {
        extrapolateLeft: "clamp",
        extrapolateRight: "clamp",
      })
    : 0;

  return (
    <div
      style={{
        position: "absolute",
        left: item.x,
        top: item.y,
        width: item.w,
        height: item.h,
        transform: `translate(-50%, -50%) translateX(${translateX}px) translateY(${floatY}px) rotate(${rot}deg)`,
        opacity: enter,
        backgroundColor: "#F1EAD6",
        backgroundImage:
          "repeating-linear-gradient(to bottom, transparent 0px, transparent 42px, rgba(190, 180, 158, 0.55) 42px, rgba(190, 180, 158, 0.55) 44px)",
        backgroundPosition: "0 102px",
        padding: "36px 40px",
        boxSizing: "border-box",
        boxShadow:
          "0 28px 64px rgba(0, 0, 0, 0.72), 0 8px 20px rgba(0, 0, 0, 0.45)",
        border: "1px solid rgba(195, 184, 160, 0.8)",
        zIndex: 20,
      }}
    >
      {/* Header */}
      <div
        style={{
          fontFamily: FONT_KH,
          fontSize: 33,
          fontWeight: 800,
          color: "#18181A",
          paddingBottom: 14,
          marginBottom: 24,
          borderBottom: "3px solid rgba(40, 38, 34, 0.82)",
        }}
      >
        {item.header}
      </div>

      {/* Staggered Bullets */}
      <div style={{ display: "flex", flexDirection: "column", gap: 24 }}>
        {item.bullets.map((raw, idx) => {
          const isAlert = raw.startsWith("!");
          const text = isAlert ? raw.slice(1) : raw;
          const isAlreadyShown =
            item.revealOnlyLast && idx < item.bullets.length - 1;
          const bDelay = item.revealOnlyLast ? 2 : delay + 8 + idx * 10;
          const bProg = isAlreadyShown
            ? 1
            : spring({
                fps,
                frame: Math.max(0, frame - bDelay),
                config: { damping: 18, stiffness: 120, mass: 0.7 },
              });

          return (
            <div
              key={idx}
              style={{
                fontFamily: FONT_KH,
                fontSize: 31,
                fontWeight: 700,
                lineHeight: 1.38,
                color: isAlert ? "#B91C1C" : "#1C1C1E",
                opacity: bProg,
                transform: `translateX(${interpolate(bProg, [0, 1], [28, 0])}px)`,
              }}
            >
              <span style={{ color: "#B91C1C", marginRight: 10 }}>›</span>
              {text}
            </div>
          );
        })}
      </div>

      {/* Animated dashed red investigation path */}
      {item.redDiagram && (
        <svg
          width={item.w - 80}
          height={76}
          style={{ position: "absolute", left: 40, bottom: 26, overflow: "visible" }}
        >
          <path
            d={`M 20,45 Q ${(item.w - 80) * 0.3},70 ${(item.w - 80) * 0.55},46 T ${item.w - 110},22`}
            fill="none"
            stroke="#C82424"
            strokeWidth={4.5}
            strokeDasharray="12 8"
            strokeDashoffset={interpolate(diagProg, [0, 1], [650, 0])}
            strokeLinecap="round"
          />
          <circle
            cx={20}
            cy={45}
            r={7 * Math.min(1, diagProg * 3)}
            fill="#C82424"
          />
          <circle
            cx={item.w - 110}
            cy={22}
            r={7 * Math.max(0, (diagProg - 0.7) / 0.3)}
            fill="#C82424"
          />
        </svg>
      )}
    </div>
  );
};

const RedStringOverlay: React.FC<{ items: StringItem[] }> = ({ items }) => {
  const frame = useCurrentFrame();
  const { fps } = useVideoConfig();

  return (
    <svg
      width={1920}
      height={1080}
      style={{
        position: "absolute",
        inset: 0,
        pointerEvents: "none",
        zIndex: 25,
      }}
    >
      <defs>
        <filter id="stringShadow" x="-15%" y="-15%" width="130%" height="130%">
          <feDropShadow dx="3" dy="7" stdDeviation="5" floodColor="#000" floodOpacity="0.65" />
        </filter>
      </defs>
      {items.map((s, idx) => {
        const delay = s.delay ?? 0;
        const cx = s.cx ?? (s.x0 + s.x1) / 2;
        const cy = s.cy ?? (s.y0 + s.y1) / 2 - 42;
        const approxLen =
          Math.hypot(cx - s.x0, cy - s.y0) + Math.hypot(s.x1 - cx, s.y1 - cy);

        const draw = s.staticEntry
          ? 1
          : interpolate(frame, [delay, delay + 24], [0, 1], {
              extrapolateLeft: "clamp",
              extrapolateRight: "clamp",
            });

        const pinStartScale = s.staticEntry
          ? 1
          : spring({
              fps,
              frame: Math.max(0, frame - delay),
              config: { damping: 12, stiffness: 180 },
            });
        const pinEndScale = s.staticEntry
          ? 1
          : spring({
              fps,
              frame: Math.max(0, frame - delay - 18),
              config: { damping: 12, stiffness: 180 },
            });

        const d = `M ${s.x0},${s.y0} Q ${cx},${cy} ${s.x1},${s.y1}`;
        return (
          <g key={idx} filter="url(#stringShadow)">
            <path
              d={d}
              fill="none"
              stroke="#DC2626"
              strokeWidth={s.dashed ? 5 : 4.2}
              strokeDasharray={s.dashed ? "14 10" : approxLen}
              strokeDashoffset={
                s.dashed
                  ? interpolate(draw, [0, 1], [approxLen, 0])
                  : approxLen * (1 - draw)
              }
              opacity={draw > 0.01 ? 1 : 0}
              strokeLinecap="round"
            />
            {s.pinStart !== false && (
              <circle
                cx={s.x0}
                cy={s.y0}
                r={11 * pinStartScale}
                fill="#DC2626"
                stroke="#FFF7ED"
                strokeWidth={2.5}
              />
            )}
            {s.pinEnd !== false && (
              <circle
                cx={s.x1}
                cy={s.y1}
                r={11 * pinEndScale}
                fill="#DC2626"
                stroke="#FFF7ED"
                strokeWidth={2.5}
              />
            )}
          </g>
        );
      })}
    </svg>
  );
};

const CrimsonHeadlineOverlay: React.FC<{ item: HeadlineItem }> = ({ item }) => {
  const frame = useCurrentFrame();
  const { fps } = useVideoConfig();

  const enter = spring({
    fps,
    frame,
    config: { damping: 16, stiffness: 95, mass: 0.9 },
  });
  const subEnter = spring({
    fps,
    frame: Math.max(0, frame - 8),
    config: { damping: 18, stiffness: 110 },
  });

  const yPos = item.y ?? 480;

  return (
    <div
      style={{
        position: "absolute",
        left: 0,
        right: 0,
        top: yPos,
        display: "flex",
        flexDirection: "column",
        alignItems: "center",
        zIndex: 35,
        pointerEvents: "none",
      }}
    >
      <div
        style={{
          fontFamily: FONT_KH,
          fontSize: 78,
          fontWeight: 800,
          color: "#E83434",
          textShadow:
            "0 8px 28px rgba(0,0,0,0.92), 0 2px 6px rgba(0,0,0,0.95)",
          opacity: enter,
          transform: `translateY(${interpolate(enter, [0, 1], [36, 0])}px) scale(${interpolate(enter, [0, 1], [0.94, 1])})`,
          textAlign: "center",
          padding: "0 48px",
        }}
      >
        {item.main}
      </div>
      {item.sub && (
        <div
          style={{
            marginTop: 22,
            backgroundColor: "rgba(10, 14, 16, 0.94)",
            color: "#F1EAD6",
            fontFamily: FONT_KH,
            fontSize: 29,
            fontWeight: 700,
            padding: "10px 28px",
            border: "1px solid rgba(255,255,255,0.14)",
            boxShadow: "0 10px 26px rgba(0,0,0,0.68)",
            opacity: subEnter,
            transform: `translateY(${interpolate(subEnter, [0, 1], [20, 0])}px)`,
          }}
        >
          {item.sub}
        </div>
      )}
    </div>
  );
};

// ==========================================================
// SINGLE BEAT RENDERER
// ==========================================================
const BeatView: React.FC<{ beat: BeatDef; durationInFrames: number; isFirst: boolean; isLast: boolean }> = ({
  beat,
  durationInFrames,
  isFirst,
  isLast,
}) => {
  const frame = useCurrentFrame();

  // Smooth opacity fades (skipped on progressive live-builds!)
  const fadeInFrames = isFirst ? 16 : beat.noFadeIn ? 0 : 8;
  const fadeOutFrames = isLast ? 48 : beat.noFadeOut ? 0 : 8;

  let opacity = 1;
  if (fadeInFrames > 0) {
    opacity *= interpolate(frame, [0, fadeInFrames], [0, 1], {
      extrapolateLeft: "clamp",
      extrapolateRight: "clamp",
    });
  }
  if (fadeOutFrames > 0) {
    opacity *= interpolate(
      frame,
      [Math.max(0, durationInFrames - fadeOutFrames), durationInFrames],
      [1, 0],
      { extrapolateLeft: "clamp", extrapolateRight: "clamp" }
    );
  }

  // Smooth gentle Ken Burns camera drift
  const prog = durationInFrames > 1 ? frame / (durationInFrames - 1) : 0;
  let camScale = 1;
  let camTx = 0;
  if (beat.camera === "in") {
    camScale = 1.0 + 0.032 * prog;
  } else if (beat.camera === "out") {
    camScale = 1.032 - 0.032 * prog;
  } else if (beat.camera === "pan_r") {
    camScale = 1.035;
    camTx = -26 * prog;
  }

  return (
    <AbsoluteFill style={{ opacity }}>
      {/* Layer 1: Dark Archival Teal Desk + Optional Real Esri Satellite Map */}
      <AbsoluteFill
        style={{
          background:
            "radial-gradient(ellipse at 50% 48%, #102A2D 0%, #09181A 60%, #050D0E 100%)",
          overflow: "hidden",
        }}
      >
        {beat.mapBg && (
          <Img
            src={staticFile(`doc536/maps/${beat.mapBg}`)}
            style={{
              width: "100%",
              height: "100%",
              objectFit: "cover",
              objectPosition: `${(beat.mapFx ?? 0.5) * 100}% ${(beat.mapFy ?? 0.5) * 100}%`,
              opacity: beat.mapOpacity ?? 0.4,
              filter: "saturate(0.52) contrast(1.14) hue-rotate(165deg) brightness(0.88)",
              transform: `scale(${(beat.mapZoom ?? 1.0) * camScale}) translateX(${camTx}px)`,
            }}
          />
        )}

        {/* Archival dark teal vignette overlay */}
        <AbsoluteFill
          style={{
            background:
              "radial-gradient(ellipse at 50% 50%, rgba(11,28,30,0.08) 38%, rgba(4,10,12,0.72) 100%)",
          }}
        />
      </AbsoluteFill>

      {/* Layer 2: Moving Evidence Board Stage */}
      <AbsoluteFill
        style={{
          transform:
            beat.camera === "still"
              ? undefined
              : `scale(${1 + (camScale - 1) * 0.45}) translateX(${camTx * 0.5}px)`,
        }}
      >
        {beat.strings && beat.strings.length > 0 && (
          <RedStringOverlay items={beat.strings} />
        )}

        {beat.photos?.map((p, i) => (
          <ArchivalPhotoCard key={i} item={p} />
        ))}

        {beat.notebooks?.map((n, i) => (
          <NotebookPaperCard key={i} item={n} />
        ))}

        {beat.labels?.map((l, i) => (
          <LabelStrip key={i} item={l} />
        ))}

        {beat.headline && <CrimsonHeadlineOverlay item={beat.headline} />}

        {beat.tempChartStep && <AnimatedTempChart step={beat.tempChartStep} />}
        {beat.leadChartStep && <AnimatedLeadChart step={beat.leadChartStep} />}
      </AbsoluteFill>
    </AbsoluteFill>
  );
};

// ==========================================================
// MASTER COMPOSITION (17,196 frames @ 30fps = exact 573.200s)
// ==========================================================
export const Doc536Scene: React.FC = () => {
  const starts = BEATS.map((b) => Math.round(b.startSec * FPS));
  starts.push(TOTAL_FRAMES);

  return (
    <AbsoluteFill style={{ backgroundColor: "#061012" }}>
      <style>{fontCSS}</style>
      {BEATS.map((beat, i) => {
        const from = starts[i];
        const dur = Math.max(1, starts[i + 1] - from);
        return (
          <Sequence key={beat.id} from={from} durationInFrames={dur}>
            <BeatView
              beat={beat}
              durationInFrames={dur}
              isFirst={i === 0}
              isLast={i === BEATS.length - 1}
            />
          </Sequence>
        );
      })}
    </AbsoluteFill>
  );
};
