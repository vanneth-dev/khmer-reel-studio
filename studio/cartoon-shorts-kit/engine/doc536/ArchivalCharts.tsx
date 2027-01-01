import React from "react";
import { interpolate, spring, useCurrentFrame, useVideoConfig } from "remotion";

const FONT_KH = "'KantumruyPro', 'Inter', sans-serif";
const FONT_EN = "'Inter', 'KantumruyPro', sans-serif";

const TEMP_POINTS: [number, number][] = [
  [530, 0.1],
  [533, 0.0],
  [535, 0.1],
  [536, -2.1],
  [537, -2.3],
  [538, -1.8],
  [539, -1.5],
  [540, -2.5],
  [541, -2.6],
  [543, -2.1],
  [545, -1.9],
  [547, -2.2],
  [550, -1.7],
  [560, -1.4],
  [580, -1.3],
  [600, -1.2],
  [620, -1.1],
  [640, -0.9],
  [660, -0.6],
  [670, -0.1],
];

const LEAD_POINTS: [number, number][] = [
  [525, 38],
  [532, 34],
  [536, 8],
  [540, 5],
  [550, 3],
  [570, 2.5],
  [590, 3],
  [610, 3.5],
  [630, 4],
  [638, 6],
  [640, 48],
  [645, 42],
  [652, 46],
  [660, 86],
  [665, 78],
  [672, 72],
];

function polylineLength(pts: [number, number][]): number {
  let total = 0;
  for (let i = 1; i < pts.length; i++) {
    const dx = pts[i][0] - pts[i - 1][0];
    const dy = pts[i][1] - pts[i - 1][1];
    total += Math.hypot(dx, dy);
  }
  return total;
}

export const AnimatedTempChart: React.FC<{ step: 1 | 2 | 3 | 4 }> = ({ step }) => {
  const frame = useCurrentFrame();
  const { fps } = useVideoConfig();

  const cardIn = step === 1
    ? spring({ fps, frame, config: { damping: 18, stiffness: 90, mass: 0.9 } })
    : 1;
  const slideY = interpolate(cardIn, [0, 1], [60, 0]);

  const W = 1440;
  const H = 760;
  const padL = 115;
  const padR = 50;
  const padT = 56;
  const padB = 82;
  const plotW = W - padL - padR;
  const plotH = H - padT - padB;

  const xOf = (yr: number) => padL + ((yr - 528) / (674 - 528)) * plotW;
  const yOf = (v: number) => padT + ((0.55 - v) / (0.55 - -3.1)) * plotH;

  const cutMap: Record<number, number> = { 1: 7, 2: 11, 3: 13, 4: TEMP_POINTS.length };
  const prevCutMap: Record<number, number> = { 1: 1, 2: 7, 3: 11, 4: 13 };
  const pts = TEMP_POINTS.slice(0, cutMap[step]).map(([y, v]): [number, number] => [xOf(y), yOf(v)]);
  const prevPts = TEMP_POINTS.slice(0, prevCutMap[step]).map(([y, v]): [number, number] => [xOf(y), yOf(v)]);

  const totalLen = polylineLength(pts);
  const prevLen = step === 1 ? 0 : polylineLength(prevPts);
  const drawProg = interpolate(frame, [4, 34], [0, 1], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });
  const drawnLen = prevLen + (totalLen - prevLen) * drawProg;
  const dashOffset = Math.max(0, totalLen - drawnLen);

  const pathD = pts.map(([x, y], i) => `${i === 0 ? "M" : "L"}${x.toFixed(1)},${y.toFixed(1)}`).join(" ");
  const yZero = yOf(0);
  const areaD = `${pathD} L${pts[pts.length - 1][0].toFixed(1)},${yZero.toFixed(1)} L${pts[0][0].toFixed(1)},${yZero.toFixed(1)} Z`;

  const pinSpring = (delay: number, alreadyShown: boolean) =>
    alreadyShown
      ? 1
      : spring({ fps, frame: Math.max(0, frame - delay), config: { damping: 14, stiffness: 130 } });

  const labels: Record<number, string> = {
    1: "536 AD  •  សីតុណ្ហភាពរដូវក្ដៅធ្លាក់ចុះ -1.5°C ទៅ -2.5°C",
    2: "540 AD  •  ភ្នំភ្លើងទី ២ ធ្លាក់ចុះបន្ថែម -1.4°C ទៅ -2.7°C",
    3: "547 AD  •  ភ្នំភ្លើងទី ៣ បន្តរដូវត្រជាក់",
    4: "536 – 660 AD  •  យុគទឹកកកតូចចុងសម័យបុរាណ (LALIA)",
  };

  const p536 = pinSpring(12, step > 1);
  const p540 = step >= 2 ? pinSpring(10, step > 2) : 0;
  const p547 = step >= 3 ? pinSpring(10, step > 3) : 0;
  const pLalia = step >= 4 ? pinSpring(18, false) : 0;

  return (
    <div
      style={{
        position: "absolute",
        inset: 0,
        display: "flex",
        flexDirection: "column",
        alignItems: "center",
        justifyContent: "center",
        opacity: cardIn,
        transform: `translateY(${slideY}px)`,
      }}
    >
      {/* Top archival black label strip */}
      <div
        style={{
          marginBottom: 18,
          backgroundColor: "rgba(12, 16, 18, 0.94)",
          color: "#F2EEE2",
          fontFamily: FONT_KH,
          fontSize: 29,
          fontWeight: 700,
          padding: "10px 28px",
          border: "1px solid rgba(255,255,255,0.14)",
          boxShadow: "0 10px 24px rgba(0,0,0,0.55)",
          letterSpacing: "0.01em",
        }}
      >
        {labels[step]}
      </div>

      {/* Cream archival paper card */}
      <div
        style={{
          width: W + 44,
          height: H + 44,
          padding: 22,
          backgroundColor: "#EFE8D5",
          transform: "rotate(-0.7deg)",
          boxShadow: "0 30px 70px rgba(0,0,0,0.72), 0 8px 22px rgba(0,0,0,0.45)",
          border: "1px solid rgba(180, 170, 148, 0.7)",
        }}
      >
        <svg width={W} height={H} style={{ backgroundColor: "#FAF6EA", display: "block" }}>
          {/* Grid lines */}
          {[-3.0, -2.5, -2.0, -1.5, -1.0, -0.5, 0.0, 0.5].map((v) => (
            <g key={v}>
              <line
                x1={padL}
                y1={yOf(v)}
                x2={W - padR}
                y2={yOf(v)}
                stroke={v === 0 ? "#64748B" : "#DDD5C0"}
                strokeWidth={v === 0 ? 2 : 1.2}
                strokeDasharray={v === 0 ? "8 6" : undefined}
              />
              <text
                x={padL - 16}
                y={yOf(v) + 6}
                textAnchor="end"
                fill="#1F2937"
                fontFamily={FONT_EN}
                fontSize={18}
                fontWeight={700}
              >
                {v > 0 ? `+${v.toFixed(1)}` : v.toFixed(1)}°
              </text>
            </g>
          ))}

          {[530, 550, 570, 590, 610, 630, 650, 670].map((yr) => (
            <g key={yr}>
              <line
                x1={xOf(yr)}
                y1={padT}
                x2={xOf(yr)}
                y2={H - padB}
                stroke="#E4DEC9"
                strokeWidth={1}
              />
              <text
                x={xOf(yr)}
                y={H - padB + 32}
                textAnchor="middle"
                fill="#1F2937"
                fontFamily={FONT_EN}
                fontSize={18}
                fontWeight={700}
              >
                {yr}
              </text>
            </g>
          ))}

          {/* LALIA shaded band on step 4 */}
          {step === 4 && (
            <rect
              x={xOf(536)}
              y={padT}
              width={xOf(660) - xOf(536)}
              height={plotH}
              fill="#1D4ED8"
              opacity={0.11 * pLalia}
            />
          )}

          {/* Area under curve */}
          <path d={areaD} fill="#1E3A5F" opacity={0.14 * drawProg} />

          {/* Smooth animated polyline */}
          <path
            d={pathD}
            fill="none"
            stroke="#1E3A5F"
            strokeWidth={5.5}
            strokeLinecap="round"
            strokeLinejoin="round"
            strokeDasharray={totalLen}
            strokeDashoffset={dashOffset}
          />

          {/* 536 AD Pin */}
          <g opacity={p536}>
            <line x1={xOf(536)} y1={padT} x2={xOf(536)} y2={H - padB} stroke="#C82828" strokeWidth={2.5} strokeDasharray="6 5" />
            <circle cx={xOf(536)} cy={yOf(-2.1)} r={11 * p536} fill="#C82828" stroke="#FAF6EA" strokeWidth={3} />
            <rect x={xOf(536) + 22} y={yOf(-0.2) - 24} width={285} height={72} rx={8} fill="#FCE7E7" stroke="#C82828" strokeWidth={2.2} />
            <text x={xOf(536) + 38} y={yOf(-0.2) + 4} fill="#991B1B" fontFamily={FONT_EN} fontSize={20} fontWeight={800}>
              536 AD: Eruption #1
            </text>
            <text x={xOf(536) + 38} y={yOf(-0.2) + 32} fill="#991B1B" fontFamily={FONT_EN} fontSize={19} fontWeight={700}>
              -1.5°C to -2.5°C
            </text>
          </g>

          {/* 540 AD Pin */}
          {step >= 2 && (
            <g opacity={p540}>
              <line x1={xOf(540)} y1={padT} x2={xOf(540)} y2={H - padB} stroke="#C82828" strokeWidth={2.5} strokeDasharray="6 5" />
              <circle cx={xOf(540)} cy={yOf(-2.5)} r={11 * p540} fill="#C82828" stroke="#FAF6EA" strokeWidth={3} />
              <rect x={xOf(556)} y={yOf(-2.45) - 22} width={295} height={72} rx={8} fill="#FCE7E7" stroke="#C82828" strokeWidth={2.2} />
              <text x={xOf(556) + 16} y={yOf(-2.45) + 6} fill="#991B1B" fontFamily={FONT_EN} fontSize={20} fontWeight={800}>
                540 AD: Eruption #2
              </text>
              <text x={xOf(556) + 16} y={yOf(-2.45) + 34} fill="#991B1B" fontFamily={FONT_EN} fontSize={19} fontWeight={700}>
                -1.4°C to -2.7°C
              </text>
            </g>
          )}

          {/* 547 AD Pin */}
          {step >= 3 && (
            <g opacity={p547}>
              <line x1={xOf(547)} y1={padT} x2={xOf(547)} y2={H - padB} stroke="#B45309" strokeWidth={2.5} strokeDasharray="6 5" />
              <circle cx={xOf(547)} cy={yOf(-2.2)} r={11 * p547} fill="#B45309" stroke="#FAF6EA" strokeWidth={3} />
              <rect x={xOf(586)} y={yOf(-1.95) - 22} width={250} height={50} rx={8} fill="#FEF3C7" stroke="#B45309" strokeWidth={2.2} />
              <text x={xOf(586) + 18} y={yOf(-1.95) + 10} fill="#92400E" fontFamily={FONT_EN} fontSize={20} fontWeight={800}>
                547 AD: Eruption #3
              </text>
            </g>
          )}

          {/* LALIA Banner */}
          {step === 4 && (
            <g opacity={pLalia} transform={`translate(0, ${(1 - pLalia) * 18})`}>
              <rect x={xOf(574)} y={yOf(-0.2) - 24} width={520} height={60} rx={10} fill="#EFE8D5" stroke="#1E3A5F" strokeWidth={2.8} />
              <text x={xOf(574) + 260} y={yOf(-0.2) + 14} textAnchor="middle" fill="#1E3A5F" fontFamily={FONT_EN} fontSize={22} fontWeight={800}>
                Late Antique Little Ice Age (536 – 660 AD)
              </text>
            </g>
          )}

          {/* Axis labels */}
          <text x={padL + plotW / 2} y={H - 18} textAnchor="middle" fill="#1F2937" fontFamily={FONT_EN} fontSize={20} fontWeight={800}>
            Year (AD)
          </text>
          <text
            x={32}
            y={padT + plotH / 2}
            textAnchor="middle"
            fill="#1F2937"
            fontFamily={FONT_EN}
            fontSize={20}
            fontWeight={800}
            transform={`rotate(-90 32 ${padT + plotH / 2})`}
          >
            Summer Temp Anomaly (°C)
          </text>
        </svg>
      </div>
    </div>
  );
};

export const AnimatedLeadChart: React.FC<{ step: 1 | 2 }> = ({ step }) => {
  const frame = useCurrentFrame();
  const { fps } = useVideoConfig();

  const cardIn = step === 1
    ? spring({ fps, frame, config: { damping: 18, stiffness: 90, mass: 0.9 } })
    : 1;
  const slideY = interpolate(cardIn, [0, 1], [60, 0]);

  const W = 1440;
  const H = 760;
  const padL = 115;
  const padR = 50;
  const padT = 56;
  const padB = 82;
  const plotW = W - padL - padR;
  const plotH = H - padT - padB;

  const xOf = (yr: number) => padL + ((yr - 522) / (675 - 522)) * plotW;
  const yOf = (v: number) => padT + ((102 - v) / 102) * plotH;

  const cut = step === 1 ? 10 : LEAD_POINTS.length;
  const pts = LEAD_POINTS.slice(0, cut).map(([y, v]): [number, number] => [xOf(y), yOf(v)]);
  const prevPts = LEAD_POINTS.slice(0, 10).map(([y, v]): [number, number] => [xOf(y), yOf(v)]);

  const totalLen = polylineLength(pts);
  const prevLen = step === 1 ? 0 : polylineLength(prevPts);
  const drawProg = interpolate(frame, [4, 38], [0, 1], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
  });
  const drawnLen = prevLen + (totalLen - prevLen) * drawProg;
  const dashOffset = Math.max(0, totalLen - drawnLen);

  const pathD = pts.map(([x, y], i) => `${i === 0 ? "M" : "L"}${x.toFixed(1)},${y.toFixed(1)}`).join(" ");
  const yBase = yOf(0);
  const areaD = `${pathD} L${pts[pts.length - 1][0].toFixed(1)},${yBase.toFixed(1)} L${pts[0][0].toFixed(1)},${yBase.toFixed(1)} Z`;

  const p536 = step > 1 ? 1 : spring({ fps, frame: Math.max(0, frame - 12), config: { damping: 14, stiffness: 120 } });
  const p640 = step === 2 ? spring({ fps, frame: Math.max(0, frame - 14), config: { damping: 14, stiffness: 120 } }) : 0;
  const p660 = step === 2 ? spring({ fps, frame: Math.max(0, frame - 24), config: { damping: 14, stiffness: 120 } }) : 0;

  const label =
    step === 1
      ? "ស្នូលទឹកកកភ្នំ Alps • សារធាតុសំណធ្លាក់ចុះស្ទើរស្មើសូន្យ (536 – 639 គ.ស.)"
      : "640 & 660 គ.ស. • សេដ្ឋកិច្ចអឺរ៉ុបងើបឡើងវិញក្រោយ ១០០ ឆ្នាំ";

  return (
    <div
      style={{
        position: "absolute",
        inset: 0,
        display: "flex",
        flexDirection: "column",
        alignItems: "center",
        justifyContent: "center",
        opacity: cardIn,
        transform: `translateY(${slideY}px)`,
      }}
    >
      <div
        style={{
          marginBottom: 18,
          backgroundColor: "rgba(12, 16, 18, 0.94)",
          color: "#F2EEE2",
          fontFamily: FONT_KH,
          fontSize: 29,
          fontWeight: 700,
          padding: "10px 28px",
          border: "1px solid rgba(255,255,255,0.14)",
          boxShadow: "0 10px 24px rgba(0,0,0,0.55)",
        }}
      >
        {label}
      </div>

      <div
        style={{
          width: W + 44,
          height: H + 44,
          padding: 22,
          backgroundColor: "#EFE8D5",
          transform: "rotate(0.7deg)",
          boxShadow: "0 30px 70px rgba(0,0,0,0.72), 0 8px 22px rgba(0,0,0,0.45)",
          border: "1px solid rgba(180, 170, 148, 0.7)",
        }}
      >
        <svg width={W} height={H} style={{ backgroundColor: "#FAF6EA", display: "block" }}>
          {[0, 20, 40, 60, 80, 100].map((v) => (
            <g key={v}>
              <line x1={padL} y1={yOf(v)} x2={W - padR} y2={yOf(v)} stroke="#DDD5C0" strokeWidth={1.2} />
              <text x={padL - 16} y={yOf(v) + 6} textAnchor="end" fill="#1F2937" fontFamily={FONT_EN} fontSize={18} fontWeight={700}>
                {v}
              </text>
            </g>
          ))}

          {[530, 550, 570, 590, 610, 630, 650, 670].map((yr) => (
            <g key={yr}>
              <line x1={xOf(yr)} y1={padT} x2={xOf(yr)} y2={H - padB} stroke="#E4DEC9" strokeWidth={1} />
              <text x={xOf(yr)} y={H - padB + 32} textAnchor="middle" fill="#1F2937" fontFamily={FONT_EN} fontSize={18} fontWeight={700}>
                {yr}
              </text>
            </g>
          ))}

          {/* Stagnation & Recovery shaded regions */}
          <rect x={xOf(536)} y={padT} width={xOf(639) - xOf(536)} height={plotH} fill="#C82828" opacity={0.08} />
          {step === 2 && (
            <rect x={xOf(640)} y={padT} width={xOf(672) - xOf(640)} height={plotH} fill="#D97706" opacity={0.14 * p640} />
          )}

          <path d={areaD} fill="#B45309" opacity={0.18 * drawProg} />
          <path
            d={pathD}
            fill="none"
            stroke="#B45309"
            strokeWidth={5.5}
            strokeLinecap="round"
            strokeLinejoin="round"
            strokeDasharray={totalLen}
            strokeDashoffset={dashOffset}
          />

          {/* 536 AD Collapse */}
          <g opacity={p536}>
            <circle cx={xOf(536)} cy={yOf(8)} r={11 * p536} fill="#C82828" stroke="#FAF6EA" strokeWidth={3} />
            <rect x={xOf(542)} y={yOf(44)} width={335} height={72} rx={8} fill="#FCE7E7" stroke="#C82828" strokeWidth={2.2} />
            <text x={xOf(542) + 18} y={yOf(44) + 28} fill="#991B1B" fontFamily={FONT_EN} fontSize={20} fontWeight={800}>
              536 AD: Economic Collapse
            </text>
            <text x={xOf(542) + 18} y={yOf(44) + 54} fill="#991B1B" fontFamily={FONT_EN} fontSize={18} fontWeight={700}>
              Lead falls near zero
            </text>
            <rect x={xOf(558)} y={yOf(22)} width={430} height={48} rx={8} fill="#FCE7E7" stroke="#C82828" strokeWidth={2} />
            <text x={xOf(558) + 215} y={yOf(22) + 31} textAnchor="middle" fill="#991B1B" fontFamily={FONT_EN} fontSize={20} fontWeight={800}>
              ~100+ Years of Economic Stagnation
            </text>
          </g>

          {/* 640 AD & 660 AD Silver Surge */}
          {step === 2 && (
            <>
              <g opacity={p640}>
                <circle cx={xOf(640)} cy={yOf(48)} r={11 * p640} fill="#B45309" stroke="#FAF6EA" strokeWidth={3} />
                <rect x={xOf(582)} y={yOf(66)} width={330} height={70} rx={8} fill="#FEF3C7" stroke="#B45309" strokeWidth={2.2} />
                <text x={xOf(582) + 16} y={yOf(66) + 28} fill="#78350F" fontFamily={FONT_EN} fontSize={19} fontWeight={800}>
                  640 AD: Silver Rebound
                </text>
                <text x={xOf(582) + 16} y={yOf(66) + 54} fill="#78350F" fontFamily={FONT_EN} fontSize={18} fontWeight={700}>
                  Melle, France silver mines
                </text>
              </g>
              <g opacity={p660}>
                <circle cx={xOf(660)} cy={yOf(86)} r={12 * p660} fill="#B45309" stroke="#FAF6EA" strokeWidth={3} />
                <rect x={xOf(592)} y={yOf(96)} width={355} height={70} rx={8} fill="#FEF3C7" stroke="#B45309" strokeWidth={2.2} />
                <text x={xOf(592) + 16} y={yOf(96) + 28} fill="#78350F" fontFamily={FONT_EN} fontSize={19} fontWeight={800}>
                  660 AD: Major Surge
                </text>
                <text x={xOf(592) + 16} y={yOf(96) + 54} fill="#78350F" fontFamily={FONT_EN} fontSize={18} fontWeight={700}>
                  Gold → Silver currency shift
                </text>
              </g>
            </>
          )}

          <text x={padL + plotW / 2} y={H - 18} textAnchor="middle" fill="#1F2937" fontFamily={FONT_EN} fontSize={20} fontWeight={800}>
            Year (AD)
          </text>
          <text
            x={32}
            y={padT + plotH / 2}
            textAnchor="middle"
            fill="#1F2937"
            fontFamily={FONT_EN}
            fontSize={19}
            fontWeight={800}
            transform={`rotate(-90 32 ${padT + plotH / 2})`}
          >
            Atmospheric Lead Index (Colle Gnifetti)
          </text>
        </svg>
      </div>
    </div>
  );
};
