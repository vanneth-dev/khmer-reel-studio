export interface PhotoItem {
  src: string; // relative to doc536/, e.g. "real/justinian_mosaic.jpg"
  x: number; // center X in 1920 space
  y: number; // center Y in 1920 space
  w: number;
  h: number;
  angle: number;
  border?: number;
  vintage?: boolean;
  labelTop?: string;
  labelBot?: string;
  stamp?: string;
  delay?: number; // frames before entrance
  staticEntry?: boolean; // skip entrance animation when carried over from previous beat
}

export interface NotebookItem {
  x: number;
  y: number;
  w: number;
  h: number;
  angle: number;
  header: string;
  bullets: string[]; // prefix "!" for crimson highlight
  redDiagram?: boolean;
  delay?: number;
  staticEntry?: boolean;
  revealOnlyLast?: boolean; // only animate the newest bullet
}

export interface StringItem {
  x0: number;
  y0: number;
  x1: number;
  y1: number;
  cx?: number;
  cy?: number;
  dashed?: boolean;
  pinStart?: boolean;
  pinEnd?: boolean;
  delay?: number;
  staticEntry?: boolean;
}

export interface LabelItem {
  x: number;
  y: number;
  text: string;
  size?: number;
  delay?: number;
  staticEntry?: boolean;
}

export interface HeadlineItem {
  main: string;
  sub?: string;
  y?: number;
}

export interface BeatDef {
  id: number;
  startSec: number;
  mapBg?: string; // relative to doc536/maps/
  mapOpacity?: number;
  mapZoom?: number;
  mapFx?: number; // 0..1
  mapFy?: number; // 0..1
  camera?: "in" | "out" | "pan_r" | "still";
  noFadeIn?: boolean;
  noFadeOut?: boolean;
  photos?: PhotoItem[];
  notebooks?: NotebookItem[];
  strings?: StringItem[];
  labels?: LabelItem[];
  headline?: HeadlineItem;
  tempChartStep?: 1 | 2 | 3 | 4;
  leadChartStep?: 1 | 2;
}

export const FPS = 30;
export const TOTAL_FRAMES = 17196; // Exact 573.200s @ 30fps

// Shortcuts for asset paths inside public/doc536/
const R_JUSTINIAN = "real/justinian_mosaic.jpg";
const R_HAGIA = "real/hagia_sophia_1852.jpg";
const R_WALLS = "real/constantinople_walls.jpg";
const R_ALPS = "real/monte_rosa_alps.jpg";
const R_ICECORE = "real/ice_core_ash.jpg";
const R_ICELAND = "real/iceland_volcano_plume.jpg";
const R_ILOPANGO = "real/ilopango_caldera.jpg";
const R_MOCHE = "real/moche_peru_vessel.jpg";
const R_PLAGUE_MIC = "real/plague_yersinia.jpg";
const R_MELLE_COIN = "real/melle_silver_coin.jpg";
const R_BLACK_DEATH = "real/black_death_1349.jpg";
const R_SPANISH_FLU = "real/spanish_flu_1918.jpg";

const P_GLOBE = "plates/p_globe.jpg";
const P_CONST = "plates/p_const.jpg";
const P_CHINA = "plates/p_china.jpg";
const P_NORDIC = "plates/p_nordic.jpg";
const P_ALPS = "plates/p_alps.jpg";
const P_VOLCANO = "plates/p_volcano.jpg";
const P_PLAGUE = "plates/p_plague.jpg";
const P_COINS = "plates/p_coins.jpg";

const M_GLOBAL = "eurasia_global.jpg";
const M_MED = "mediterranean_byzantium.jpg";
const M_CHINA = "east_asia_china.jpg";
const M_NORTH = "north_europe_ireland_scand.jpg";
const M_PERU = "south_america_peru.jpg";
const M_ALPS = "swiss_alps_iceland.jpg";
const M_PLAGUE = "egypt_constantinople_plague.jpg";
const M_FRANCE = "france_melle_europe.jpg";

export const BEATS: BeatDef[] = [
  // ================= HOOK & INTRO (Beats 01 - 14) =================
  {
    id: 1,
    startSec: 0.0,
    camera: "in",
    photos: [
      {
        src: P_GLOBE,
        x: 960,
        y: 540,
        w: 1080,
        h: 640,
        angle: -1.8,
        labelTop: "536 AD  •  សាកស្រមៃថា...",
      },
    ],
  },
  {
    id: 2,
    startSec: 5.74,
    camera: "out",
    photos: [
      { src: P_GLOBE, x: 520, y: 490, w: 640, h: 400, angle: -5.2, delay: 0 },
      {
        src: P_CONST,
        x: 1100,
        y: 545,
        w: 980,
        h: 580,
        angle: 2.2,
        labelTop: "ព្រះអាទិត្យបាត់ពន្លឺ  •  គ្មានកម្ដៅ",
        delay: 6,
      },
    ],
  },
  {
    id: 3,
    startSec: 11.24,
    camera: "in",
    photos: [
      { src: P_CONST, x: 575, y: 540, w: 820, h: 520, angle: -2.5 },
    ],
    notebooks: [
      {
        x: 1385,
        y: 540,
        w: 620,
        h: 420,
        angle: 2.0,
        header: "536 AD • ភាពងងឹត",
        bullets: ["មិនមែនត្រឹម ១ ថ្ងៃ", "មិនមែនត្រឹម ១ សប្ដាហ៍..."],
        delay: 8,
      },
    ],
  },
  {
    id: 4,
    startSec: 17.12,
    camera: "in",
    photos: [
      {
        src: P_GLOBE,
        x: 960,
        y: 540,
        w: 1120,
        h: 650,
        angle: -1.2,
        labelTop: "536 គ.ស.  •  ឆ្នាំដ៏អាក្រក់បំផុតក្នុងប្រវត្តិសាស្ត្រ",
        stamp: "១៨ ខែ ងងឹត",
      },
    ],
  },
  // Beats 05 - 08: Progressive Evidence-Board Comparison (1349 Black Death -> 1918 Spanish Flu -> 536 AD)
  {
    id: 5,
    startSec: 21.02,
    mapBg: M_GLOBAL,
    mapOpacity: 0.34,
    camera: "still",
    noFadeOut: true,
    labels: [
      { x: 960, y: 82, text: "តើឆ្នាំណាជាឆ្នាំដ៏អាក្រក់បំផុតក្នុងប្រវត្តិសាស្ត្រ?", size: 34 },
    ],
  },
  {
    id: 6,
    startSec: 25.72,
    mapBg: M_GLOBAL,
    mapOpacity: 0.34,
    camera: "still",
    noFadeIn: true,
    noFadeOut: true,
    labels: [
      { x: 960, y: 82, text: "តើឆ្នាំណាជាឆ្នាំដ៏អាក្រក់បំផុតក្នុងប្រវត្តិសាស្ត្រ?", size: 34, staticEntry: true },
    ],
    photos: [
      {
        src: R_BLACK_DEATH,
        x: 355,
        y: 560,
        w: 500,
        h: 460,
        angle: -3.0,
        border: 18,
        labelTop: "1349 AD • ជំងឺប៉េស្តខ្មៅ",
        labelBot: "សម្លាប់អឺរ៉ុបពាក់កណ្ដាល",
      },
    ],
  },
  {
    id: 7,
    startSec: 32.06,
    mapBg: M_GLOBAL,
    mapOpacity: 0.34,
    camera: "still",
    noFadeIn: true,
    noFadeOut: true,
    labels: [
      { x: 960, y: 82, text: "តើឆ្នាំណាជាឆ្នាំដ៏អាក្រក់បំផុតក្នុងប្រវត្តិសាស្ត្រ?", size: 34, staticEntry: true },
    ],
    photos: [
      {
        src: R_BLACK_DEATH,
        x: 355,
        y: 560,
        w: 500,
        h: 460,
        angle: -3.0,
        border: 18,
        labelTop: "1349 AD • ជំងឺប៉េស្តខ្មៅ",
        labelBot: "សម្លាប់អឺរ៉ុបពាក់កណ្ដាល",
        staticEntry: true,
      },
      {
        src: R_SPANISH_FLU,
        x: 960,
        y: 560,
        w: 500,
        h: 460,
        angle: 1.4,
        border: 18,
        labelTop: "1918 AD • ផ្ដាសាយធំសកល",
        labelBot: "ផ្ទុះរាតត្បាតពេញពិភពលោក",
      },
    ],
  },
  {
    id: 8,
    startSec: 38.22,
    mapBg: M_GLOBAL,
    mapOpacity: 0.34,
    camera: "still",
    noFadeIn: true,
    labels: [
      { x: 960, y: 82, text: "តើឆ្នាំណាជាឆ្នាំដ៏អាក្រក់បំផុតក្នុងប្រវត្តិសាស្ត្រ?", size: 34, staticEntry: true },
    ],
    photos: [
      {
        src: R_BLACK_DEATH,
        x: 355,
        y: 560,
        w: 500,
        h: 460,
        angle: -3.0,
        border: 18,
        labelTop: "1349 AD • ជំងឺប៉េស្តខ្មៅ",
        labelBot: "សម្លាប់អឺរ៉ុបពាក់កណ្ដាល",
        staticEntry: true,
      },
      {
        src: R_SPANISH_FLU,
        x: 960,
        y: 560,
        w: 500,
        h: 460,
        angle: 1.4,
        border: 18,
        labelTop: "1918 AD • ផ្ដាសាយធំសកល",
        labelBot: "ផ្ទុះរាតត្បាតពេញពិភពលោក",
        staticEntry: true,
      },
      {
        src: P_GLOBE,
        x: 1560,
        y: 560,
        w: 510,
        h: 460,
        angle: 3.0,
        border: 18,
        labelTop: "HARVARD • MICHAEL McCORMICK",
        labelBot: "ឆ្នាំដ៏មហន្តរាយបំផុត",
        stamp: "536 AD",
      },
    ],
  },
  {
    id: 9,
    startSec: 47.72,
    mapBg: M_MED,
    mapOpacity: 0.34,
    camera: "in",
    photos: [
      {
        src: R_HAGIA,
        x: 960,
        y: 540,
        w: 1080,
        h: 630,
        angle: 1.4,
        labelTop: "536 គ.ស.  •  សាស្ត្រាចារ្យ MICHAEL McCORMICK (HARVARD)",
        stamp: "536 AD",
      },
    ],
  },
  // Beats 10 - 12: Fast stacking evidence montage (Real Byzantine + China + Nordic)
  {
    id: 10,
    startSec: 51.58,
    mapBg: M_GLOBAL,
    mapOpacity: 0.34,
    camera: "out",
    noFadeOut: true,
    photos: [
      {
        src: R_JUSTINIAN,
        x: 520,
        y: 510,
        w: 760,
        h: 490,
        angle: -3.5,
        labelTop: "បំផ្លាញអាណាចក្រធំៗ",
      },
    ],
  },
  {
    id: 11,
    startSec: 55.44,
    mapBg: M_GLOBAL,
    mapOpacity: 0.34,
    camera: "in",
    noFadeIn: true,
    noFadeOut: true,
    photos: [
      { src: R_JUSTINIAN, x: 520, y: 510, w: 760, h: 490, angle: -3.5, staticEntry: true },
      {
        src: P_CHINA,
        x: 1080,
        y: 525,
        w: 780,
        h: 490,
        angle: 2.8,
        labelTop: "ព្រិលធ្លាក់ខែសីហានៅចិន",
      },
    ],
  },
  {
    id: 12,
    startSec: 58.06,
    mapBg: M_GLOBAL,
    mapOpacity: 0.34,
    camera: "out",
    noFadeIn: true,
    photos: [
      { src: R_JUSTINIAN, x: 520, y: 510, w: 760, h: 490, angle: -3.5, staticEntry: true },
      { src: P_CHINA, x: 1080, y: 525, w: 780, h: 490, angle: 2.8, staticEntry: true },
      {
        src: P_NORDIC,
        x: 1420,
        y: 605,
        w: 740,
        h: 470,
        angle: -2.2,
        labelTop: "គ្រោះទុរ្ភិក្សពេញពិភពលោក",
      },
    ],
  },
  {
    id: 13,
    startSec: 60.8,
    mapBg: M_ALPS,
    mapOpacity: 0.34,
    camera: "in",
    photos: [
      {
        src: R_ALPS,
        x: 960,
        y: 540,
        w: 1080,
        h: 630,
        angle: -1.5,
        labelTop: "អាថ៌កំបាំង ១,៤០០ ឆ្នាំ  •  ស្នូលទឹកកកភ្នំ ALPS",
      },
    ],
  },
  {
    id: 14,
    startSec: 70.2,
    mapBg: M_GLOBAL,
    mapOpacity: 0.54,
    camera: "pan_r",
    strings: [
      { x0: 715, y0: 420, x1: 420, y1: 740, delay: 4 },
      { x0: 1340, y0: 445, x1: 1520, y1: 740, delay: 10 },
    ],
    labels: [
      { x: 715, y: 380, text: "CONSTANTINOPLE", size: 22, delay: 6 },
      { x: 520, y: 290, text: "IRELAND & NORDIC", size: 22, delay: 10 },
      { x: 1340, y: 405, text: "ប្រទេសចិន • ខែសីហា 536", size: 22, delay: 14 },
    ],
    photos: [
      { src: R_HAGIA, x: 400, y: 770, w: 460, h: 290, angle: -3.5, border: 14, delay: 8 },
      { src: P_CHINA, x: 1520, y: 770, w: 460, h: 290, angle: 3.2, border: 14, delay: 14 },
    ],
    headline: {
      main: "ផែនទីពិភពលោក ឆ្នាំ 536 គ.ស.",
      sub: "មហន្តរាយដែលប្ដូរដំណើរប្រវត្តិសាស្ត្រមនុស្សជាតិ",
      y: 120,
    },
  },

  // ================= CHAPTER 1 (Beats 15 - 27) =================
  {
    id: 15,
    startSec: 79.44,
    mapBg: M_MED,
    mapOpacity: 0.46,
    camera: "in",
    photos: [
      { src: R_WALLS, x: 1460, y: 280, w: 540, h: 330, angle: 3.0, border: 16, delay: 6 },
    ],
    headline: {
      main: "អ័ព្ទអាថ៌កំបាំង ១៨ ខែ",
      sub: "ជំពូកទី ១  •  536 AD  •  EUROPE, MIDDLE EAST & ASIA",
      y: 470,
    },
  },
  {
    id: 16,
    startSec: 85.02,
    mapBg: M_GLOBAL,
    mapOpacity: 0.56,
    camera: "out",
    strings: [
      { x0: 580, y0: 340, x1: 800, y1: 480, dashed: true, delay: 4 },
      { x0: 800, y0: 480, x1: 1280, y1: 430, dashed: true, delay: 16 },
    ],
    labels: [
      { x: 580, y: 295, text: "អឺរ៉ុប", size: 28, delay: 4 },
      { x: 800, y: 530, text: "មជ្ឈិមបូព៌ា", size: 28, delay: 14 },
      { x: 1280, y: 385, text: "ទ្វីបអាស៊ី", size: 28, delay: 22 },
      { x: 960, y: 920, text: "អ័ព្ទស្ងួតក្រាស់គ្របដណ្ដប់លើផ្ទៃមេឃ", size: 30, delay: 26 },
    ],
  },
  {
    id: 17,
    startSec: 91.94,
    mapBg: M_MED,
    mapOpacity: 0.4,
    camera: "in",
    strings: [{ x0: 1080, y0: 340, x1: 740, y1: 540, delay: 4 }],
    labels: [{ x: 1080, y: 295, text: "CONSTANTINOPLE", size: 24, delay: 4 }],
    photos: [
      {
        src: R_WALLS,
        x: 680,
        y: 575,
        w: 880,
        h: 540,
        angle: -2.2,
        labelTop: "PROCOPIUS  •  អ្នកប្រវត្តិសាស្ត្រប៊ីហ្សង់តាំង",
        delay: 8,
      },
    ],
  },
  {
    id: 18,
    startSec: 100.36,
    mapBg: M_MED,
    mapOpacity: 0.32,
    camera: "in",
    noFadeOut: true,
    photos: [
      {
        src: P_CONST,
        x: 540,
        y: 540,
        w: 780,
        h: 490,
        angle: -3.0,
        labelTop: "536 AD • CONSTANTINOPLE",
      },
    ],
    notebooks: [
      {
        x: 1390,
        y: 540,
        w: 680,
        h: 520,
        angle: 2.2,
        header: "PROCOPIUS • កំណត់ត្រា",
        bullets: [
          "ព្រះអាទិត្យបញ្ចេញពន្លឺស្រអាប់",
          "ដូចពន្លឺព្រះច័ន្ទពេញមួយឆ្នាំ",
          "!មើលទៅដូចមានសូរ្យគ្រាសជាប់",
        ],
        redDiagram: true,
        delay: 8,
      },
    ],
  },
  {
    id: 19,
    startSec: 108.82,
    mapBg: M_MED,
    mapOpacity: 0.32,
    camera: "in",
    noFadeIn: true,
    photos: [
      {
        src: P_CONST,
        x: 540,
        y: 540,
        w: 780,
        h: 490,
        angle: -3.0,
        stamp: "សង្គ្រាម & ជំងឺ",
        staticEntry: true,
      },
    ],
    notebooks: [
      {
        x: 1390,
        y: 540,
        w: 680,
        h: 520,
        angle: 2.2,
        header: "PROCOPIUS • បន្ត",
        bullets: [
          "មនុស្សលោកមិនដែលរួចផុតពី",
          "!សង្គ្រាម និងជំងឺរាតត្បាត",
          "ដែលនាំទៅរកសេចក្ដីស្លាប់ឡើយ",
        ],
        delay: 4,
      },
    ],
  },
  {
    id: 20,
    startSec: 118.58,
    mapBg: M_MED,
    mapOpacity: 0.56,
    mapZoom: 1.18,
    mapFx: 0.38,
    mapFy: 0.45,
    camera: "in",
    strings: [{ x0: 780, y0: 460, x1: 1320, y1: 520, delay: 4 }],
    labels: [{ x: 780, y: 415, text: "ប្រទេសអ៊ីតាលី • 536 AD", size: 26, delay: 4 }],
    notebooks: [
      {
        x: 1360,
        y: 540,
        w: 620,
        h: 460,
        angle: 2.0,
        header: "CASSIODORUS • រ៉ូម៉ាំង",
        bullets: [
          "មន្ត្រីជាន់ខ្ពស់រ៉ូម៉ាំង",
          "សរសេរលិខិតរៀបរាប់",
          "ភាពភ័យខ្លាចរបស់ប្រជាជន",
        ],
        delay: 10,
      },
    ],
  },
  {
    id: 21,
    startSec: 125.9,
    mapBg: M_MED,
    mapOpacity: 0.35,
    camera: "out",
    photos: [
      {
        src: P_CONST,
        x: 610,
        y: 540,
        w: 860,
        h: 530,
        angle: -2.2,
        labelTop: "ពន្លឺព្រះអាទិត្យប្រែជាពណ៌ខៀវ",
        labelBot: "ពេលថ្ងៃត្រង់ គ្មានស្រមោលលើដីសោះ",
      },
    ],
    notebooks: [
      {
        x: 1455,
        y: 540,
        w: 560,
        h: 460,
        angle: 2.4,
        header: "536 AD • ITALY",
        bullets: [
          "ពន្លឺព្រះអាទិត្យពណ៌ខៀវ",
          "!ថ្ងៃត្រង់គ្មានស្រមោល",
          "ប្រជាជនភ័យស្លន់ស្លោ",
        ],
        delay: 8,
      },
    ],
  },
  // Beats 22 - 24: Cassiodorus 3 Seasons progressive line-by-line!
  {
    id: 22,
    startSec: 133.54,
    mapBg: M_MED,
    mapOpacity: 0.32,
    camera: "still",
    noFadeOut: true,
    photos: [
      { src: R_HAGIA, x: 440, y: 560, w: 640, h: 420, angle: -4.0, border: 18 },
    ],
    notebooks: [
      {
        x: 1245,
        y: 540,
        w: 820,
        h: 520,
        angle: 1.5,
        header: "CASSIODORUS • 536 AD",
        bullets: ["រដូវរងា គ្មានព្យុះ"],
      },
    ],
  },
  {
    id: 23,
    startSec: 138.84,
    mapBg: M_MED,
    mapOpacity: 0.32,
    camera: "still",
    noFadeIn: true,
    noFadeOut: true,
    photos: [
      { src: R_HAGIA, x: 440, y: 560, w: 640, h: 420, angle: -4.0, border: 18, staticEntry: true },
    ],
    notebooks: [
      {
        x: 1245,
        y: 540,
        w: 820,
        h: 520,
        angle: 1.5,
        header: "CASSIODORUS • 536 AD",
        bullets: ["រដូវរងា គ្មានព្យុះ", "រដូវផ្ការីក គ្មានភាពកក់ក្ដៅ"],
        staticEntry: true,
        revealOnlyLast: true,
      },
    ],
  },
  {
    id: 24,
    startSec: 140.98,
    mapBg: M_MED,
    mapOpacity: 0.32,
    camera: "still",
    noFadeIn: true,
    photos: [
      { src: R_HAGIA, x: 440, y: 560, w: 640, h: 420, angle: -4.0, border: 18, staticEntry: true },
    ],
    notebooks: [
      {
        x: 1245,
        y: 540,
        w: 820,
        h: 520,
        angle: 1.5,
        header: "CASSIODORUS • 536 AD",
        bullets: [
          "រដូវរងា គ្មានព្យុះ",
          "រដូវផ្ការីក គ្មានភាពកក់ក្ដៅ",
          "!និងរដូវក្ដៅ គ្មានកម្ដៅ",
        ],
        redDiagram: true,
        staticEntry: true,
        revealOnlyLast: true,
      },
    ],
  },
  // Beats 25 - 27: Michael the Syrian progressive notebook + stamps
  {
    id: 25,
    startSec: 143.66,
    mapBg: M_MED,
    mapOpacity: 0.32,
    camera: "still",
    noFadeOut: true,
    photos: [
      {
        src: P_CONST,
        x: 540,
        y: 540,
        w: 780,
        h: 490,
        angle: -2.5,
        labelTop: "MICHAEL THE SYRIAN",
        stamp: "18 ខែ",
      },
    ],
    notebooks: [
      {
        x: 1390,
        y: 540,
        w: 660,
        h: 480,
        angle: 2.0,
        header: "កំណត់ត្រា • 536 AD",
        bullets: ["ភាពងងឹតអូសបន្លាយ ១៨ ខែ"],
        delay: 6,
      },
    ],
  },
  {
    id: 26,
    startSec: 150.54,
    mapBg: M_MED,
    mapOpacity: 0.32,
    camera: "still",
    noFadeIn: true,
    photos: [
      {
        src: P_CONST,
        x: 540,
        y: 540,
        w: 780,
        h: 490,
        angle: -2.5,
        labelTop: "MICHAEL THE SYRIAN",
        stamp: "៤ ម៉ោង/ថ្ងៃ",
        staticEntry: true,
      },
    ],
    notebooks: [
      {
        x: 1390,
        y: 540,
        w: 660,
        h: 480,
        angle: 2.0,
        header: "កំណត់ត្រា • 536 AD",
        bullets: ["ភាពងងឹតអូសបន្លាយ ១៨ ខែ", "!ពន្លឺខ្សោយត្រឹម ៤ ម៉ោង/ថ្ងៃ"],
        staticEntry: true,
        revealOnlyLast: true,
      },
    ],
  },
  {
    id: 27,
    startSec: 154.42,
    mapBg: M_MED,
    mapOpacity: 0.32,
    camera: "out",
    photos: [
      {
        src: P_CONST,
        x: 540,
        y: 540,
        w: 780,
        h: 490,
        angle: -2.5,
        stamp: "ដំណាំខូចខាត",
      },
    ],
    notebooks: [
      {
        x: 1390,
        y: 540,
        w: 660,
        h: 480,
        angle: 2.0,
        header: "ផលប៉ះពាល់កសិកម្ម",
        bullets: [
          "ផ្លែឈើមិនទុំ",
          "ស្រូវសាលីមិនចេញគ្រាប់",
          "!ស្រាទំពាំងបាយជូរជូរហួស",
        ],
        delay: 6,
      },
    ],
  },

  // ================= CHAPTER 2 (Beats 28 - 36) =================
  {
    id: 28,
    startSec: 161.72,
    mapBg: M_GLOBAL,
    mapOpacity: 0.46,
    camera: "in",
    photos: [
      { src: P_CHINA, x: 440, y: 270, w: 480, h: 300, angle: -3.5, border: 14, delay: 4 },
      { src: P_NORDIC, x: 1480, y: 270, w: 480, h: 300, angle: 3.5, border: 14, delay: 10 },
    ],
    headline: {
      main: "គ្រោះទុរ្ភិក្សពេញពិភពលោក",
      sub: "ជំពូកទី ២  •  CHINA • IRELAND • SCANDINAVIA • PERU",
      y: 520,
    },
  },
  {
    id: 29,
    startSec: 174.4,
    mapBg: M_CHINA,
    mapOpacity: 0.56,
    camera: "in",
    strings: [{ x0: 960, y0: 440, x1: 1380, y1: 540, delay: 4 }],
    labels: [{ x: 960, y: 395, text: "ភាគខាងជើងប្រទេសចិន", size: 26, delay: 4 }],
    photos: [
      {
        src: P_CHINA,
        x: 1380,
        y: 560,
        w: 680,
        h: 430,
        angle: 2.5,
        labelTop: "ខែសីហា 536 គ.ស.",
        delay: 10,
      },
    ],
  },
  {
    id: 30,
    startSec: 180.78,
    mapBg: M_CHINA,
    mapOpacity: 0.35,
    camera: "out",
    photos: [
      {
        src: P_CHINA,
        x: 960,
        y: 540,
        w: 1100,
        h: 640,
        angle: -1.6,
        labelTop: "ប្រទេសចិន  •  ខែសីហា 536 គ.ស.",
        stamp: "ព្រិលកណ្ដាលរដូវក្ដៅ",
      },
    ],
  },
  {
    id: 31,
    startSec: 184.58,
    mapBg: M_CHINA,
    mapOpacity: 0.32,
    camera: "in",
    photos: [{ src: P_CHINA, x: 560, y: 540, w: 800, h: 500, angle: -2.8 }],
    notebooks: [
      {
        x: 1400,
        y: 540,
        w: 640,
        h: 480,
        angle: 2.0,
        header: "ប្រទេសចិន • 536 AD",
        bullets: [
          "ព្រិលធ្លាក់កណ្ដាលខែសីហា",
          "ដំណាំស្រូវខូចខាតធ្ងន់ធ្ងរ",
          "!គ្រោះអត់ឃ្លានភាគខាងជើង",
        ],
        delay: 8,
      },
    ],
  },
  {
    id: 32,
    startSec: 193.42,
    mapBg: M_NORTH,
    mapOpacity: 0.56,
    camera: "in",
    strings: [{ x0: 540, y0: 620, x1: 1260, y1: 540, delay: 4 }],
    labels: [{ x: 540, y: 575, text: "ប្រទេសអៀរឡង់ (IRELAND)", size: 26, delay: 4 }],
    notebooks: [
      {
        x: 1300,
        y: 540,
        w: 640,
        h: 460,
        angle: 2.0,
        header: "ANNALS OF ULSTER",
        bullets: [
          "កំណត់ត្រាបុរាណអៀរឡង់",
          "Annals of Ulster",
          "Annals of Inisfallen",
        ],
        delay: 10,
      },
    ],
  },
  {
    id: 33,
    startSec: 205.14,
    mapBg: M_NORTH,
    mapOpacity: 0.38,
    camera: "in",
    notebooks: [
      {
        x: 960,
        y: 540,
        w: 840,
        h: 520,
        angle: -1.4,
        header: "IRELAND • 536 – 539 AD",
        bullets: [
          "!«គ្មាននំប៉័ងបរិភោគ»",
          "ដំណាំស្រូវសាលីខូចខាត",
          "៣ ឆ្នាំជាប់ៗគ្នា (536–539)",
        ],
        redDiagram: true,
      },
    ],
  },
  {
    id: 34,
    startSec: 215.76,
    mapBg: M_NORTH,
    mapOpacity: 0.38,
    camera: "in",
    strings: [{ x0: 1140, y0: 420, x1: 740, y1: 560, delay: 4 }],
    labels: [{ x: 1140, y: 375, text: "SCANDINAVIA", size: 24, delay: 4 }],
    photos: [
      {
        src: P_NORDIC,
        x: 680,
        y: 560,
        w: 880,
        h: 540,
        angle: -2.2,
        labelTop: "ស្កង់ឌីណាវី • ភូមិលែងមានមនុស្សរស់នៅ",
        delay: 8,
      },
    ],
  },
  {
    id: 35,
    startSec: 223.58,
    mapBg: M_NORTH,
    mapOpacity: 0.32,
    camera: "out",
    photos: [
      {
        src: P_NORDIC,
        x: 960,
        y: 540,
        w: 1100,
        h: 640,
        angle: 1.5,
        labelTop: "រឿងព្រេងបុរាណ NORDIC  •  រដូវរងា ៣ ឆ្នាំគ្មានរដូវក្ដៅ",
        stamp: "FIMBULWINTER",
      },
    ],
  },
  {
    id: 36,
    startSec: 237.66,
    mapBg: M_PERU,
    mapOpacity: 0.56,
    camera: "in",
    strings: [{ x0: 840, y0: 470, x1: 1240, y1: 520, delay: 4 }],
    labels: [{ x: 840, y: 420, text: "ប្រទេសប៉េរូ (MOCHE)", size: 26, delay: 4 }],
    photos: [
      {
        src: R_MOCHE,
        x: 420,
        y: 540,
        w: 440,
        h: 560,
        angle: -3.2,
        border: 18,
        labelBot: "វត្ថុបុរាណអរិយធម៌ MOCHE",
        delay: 8,
      },
    ],
    notebooks: [
      {
        x: 1390,
        y: 540,
        w: 620,
        h: 460,
        angle: 2.2,
        header: "PERU • អាមេរិកខាងត្បូង",
        bullets: [
          "គ្រោះរាំងស្ងួតធ្ងន់ធ្ងរ",
          "បំផ្លាញប្រព័ន្ធធារាសាស្ត្រ",
          "!អរិយធម៌ Moche ចុះខ្សោយ",
        ],
        delay: 12,
      },
    ],
  },

  // ================= CHAPTER 3 (Beats 37 - 48) =================
  {
    id: 37,
    startSec: 249.02,
    mapBg: M_ALPS,
    mapOpacity: 0.46,
    camera: "in",
    photos: [
      { src: R_ALPS, x: 1460, y: 290, w: 540, h: 330, angle: 3.0, border: 16, delay: 6 },
    ],
    headline: {
      main: "អាថ៌កំបាំងក្នុងស្នូលទឹកកកភ្នំ Alps",
      sub: "ជំពូកទី ៣  •  2018 DISCOVERY  •  COLLE GNIFETTI ICE CORE",
      y: 500,
    },
  },
  {
    id: 38,
    startSec: 258.16,
    mapBg: M_ALPS,
    mapOpacity: 0.32,
    camera: "out",
    photos: [
      {
        src: P_CONST,
        x: 580,
        y: 540,
        w: 820,
        h: 510,
        angle: -2.4,
        stamp: "ប្រផ្នូលអាក្រក់?",
      },
    ],
    notebooks: [
      {
        x: 1410,
        y: 540,
        w: 620,
        h: 460,
        angle: 2.0,
        header: "អាថ៌កំបាំង ១,៤០០ ឆ្នាំ",
        bullets: [
          "ផ្ទុះនៅតំបន់ដាច់ស្រយាល",
          "មនុស្សបុរាណមិនឮសំឡេង",
          "!គិតថាជាប្រផ្នូលពីស្ថានសួគ៌",
        ],
        delay: 8,
      },
    ],
  },
  {
    id: 39,
    startSec: 266.44,
    mapBg: M_ALPS,
    mapOpacity: 0.34,
    camera: "in",
    photos: [
      {
        src: R_ALPS,
        x: 960,
        y: 540,
        w: 1080,
        h: 630,
        angle: -1.6,
        labelTop: "ឆ្នាំ 2018  •  MICHAEL McCORMICK (HARVARD) & PAUL MAYEWSKI (MAINE)",
      },
    ],
  },
  {
    id: 40,
    startSec: 277.34,
    mapBg: M_ALPS,
    mapOpacity: 0.34,
    camera: "out",
    photos: [
      {
        src: R_ICECORE,
        x: 560,
        y: 540,
        w: 800,
        h: 500,
        angle: -2.6,
        stamp: "72 METERS",
        labelBot: "ស្នូលទឹកកកពិតមានស្រទាប់ផេះភ្នំភ្លើង",
      },
    ],
    notebooks: [
      {
        x: 1400,
        y: 540,
        w: 660,
        h: 480,
        angle: 2.0,
        header: "COLLE GNIFETTI • SWISS ALPS",
        bullets: [
          "ខួងយកស្នូលទឹកកក ៧២ ម៉ែត្រ",
          "សៀវភៅកំណត់ហេតុធម្មជាតិ",
          "!រក្សាទុកភាគល្អិត ២,០០០ ឆ្នាំ",
        ],
        delay: 8,
      },
    ],
  },
  {
    id: 41,
    startSec: 292.14,
    mapBg: M_ALPS,
    mapOpacity: 0.32,
    camera: "in",
    photos: [
      {
        src: P_ALPS,
        x: 960,
        y: 540,
        w: 1080,
        h: 630,
        angle: 1.4,
        labelTop: "ស្រទាប់ទឹកកកឆ្នាំ 536  •  កម្ទេចកញ្ចក់ភ្នំភ្លើង & សារធាតុស៊ុលហ្វាត",
      },
    ],
  },
  {
    id: 42,
    startSec: 304.26,
    mapBg: M_ALPS,
    mapOpacity: 0.58,
    camera: "in",
    strings: [
      { x0: 795, y0: 290, x1: 1180, y1: 740, cx: 1060, cy: 420, dashed: true, delay: 4 },
      { x0: 795, y0: 290, x1: 490, y1: 520, delay: 12 },
    ],
    labels: [
      { x: 795, y: 240, text: "ប្រទេសអ៊ីស្លង់ (ICELAND) • 536 AD", size: 24, delay: 4 },
      { x: 1180, y: 795, text: "COLLE GNIFETTI (ភ្នំ ALPS)", size: 24, delay: 14 },
    ],
    photos: [
      {
        src: R_ICELAND,
        x: 380,
        y: 680,
        w: 540,
        h: 350,
        angle: -3.5,
        border: 16,
        labelTop: "ភ្នំភ្លើងអឌ្ឍគោលខាងជើង",
        delay: 10,
      },
    ],
  },
  {
    id: 43,
    startSec: 318.76,
    camera: "in",
    photos: [
      {
        src: R_ICELAND,
        x: 960,
        y: 540,
        w: 1120,
        h: 650,
        angle: -1.4,
        labelTop: "ខុសពីភ្នំភ្លើងធម្មតា  •  កម្លាំងផ្ទុះដ៏មហិមាឆ្នាំ 536",
      },
    ],
  },
  {
    id: 44,
    startSec: 325.6,
    camera: "in",
    photos: [
      {
        src: P_VOLCANO,
        x: 560,
        y: 540,
        w: 820,
        h: 510,
        angle: -2.6,
        stamp: "25 KM",
      },
    ],
    notebooks: [
      {
        x: 1400,
        y: 540,
        w: 660,
        h: 480,
        angle: 2.0,
        header: "ស្រទាប់ STRATOSPHERE",
        bullets: [
          "បាញ់ផេះ & ស៊ុលហ្វួរឡើង 25 km",
          "!ហួសពីស្រទាប់ពពកភ្លៀង",
          "គ្មានទឹកភ្លៀងលាងជម្រះ",
        ],
        redDiagram: true,
        delay: 8,
      },
    ],
  },
  {
    id: 45,
    startSec: 335.5,
    camera: "out",
    photos: [
      {
        src: R_ILOPANGO,
        x: 560,
        y: 540,
        w: 820,
        h: 510,
        angle: -2.6,
        labelTop: "យន្តការបិទពន្លឺព្រះអាទិត្យ",
        labelBot: "មាត់ភ្នំភ្លើងបុរាណ ILOPANGO",
      },
    ],
    notebooks: [
      {
        x: 1400,
        y: 540,
        w: 660,
        h: 480,
        angle: 2.0,
        header: "ប្រតិកម្មលើបរិយាកាស",
        bullets: [
          "ឧស្ម័នស៊ុលហ្វួរ + ចំហាយទឹក",
          "!→ ដំណក់អ័ព្ទស៊ុលហ្វាតរាប់លានតោន",
          "ខ្យល់បក់រាលដាលពេញអឌ្ឍគោល",
        ],
        delay: 8,
      },
    ],
  },
  {
    id: 46,
    startSec: 346.98,
    camera: "in",
    photos: [
      {
        src: P_GLOBE,
        x: 960,
        y: 540,
        w: 1120,
        h: 650,
        angle: 1.4,
        labelTop: "ប្រៀបដូចកញ្ចក់រាប់ពាន់លានបន្ទះ  •  ជះពន្លឺព្រះអាទិត្យទៅអវកាសវិញ",
      },
    ],
  },
  {
    id: 47,
    startSec: 357.82,
    camera: "out",
    photos: [
      {
        src: P_CONST,
        x: 960,
        y: 540,
        w: 1100,
        h: 640,
        angle: -1.6,
        labelTop: "ព្រះអាទិត្យមិនមែនរលត់ទេ  •  តែពន្លឺមិនអាចឆ្លងកាត់អស់ ១៨ ខែ",
        stamp: "១៨ ខែ",
      },
    ],
  },
  {
    id: 48,
    startSec: 366.5,
    mapBg: M_GLOBAL,
    mapOpacity: 0.28,
    camera: "still",
    tempChartStep: 1,
  },

  // ================= CHAPTER 4 (Beats 49 - 57) =================
  {
    id: 49,
    startSec: 376.22,
    mapBg: M_PLAGUE,
    mapOpacity: 0.46,
    camera: "in",
    noFadeOut: true,
    photos: [
      { src: R_JUSTINIAN, x: 1460, y: 290, w: 540, h: 330, angle: 3.0, border: 16, delay: 6 },
    ],
    headline: {
      main: "យុគទឹកកកតូច និងជំងឺប៉េស្ត Justinian",
      sub: "ជំពូកទី ៤  •  540 – 660 AD  •  TRIPLE ERUPTIONS & THE PLAGUE",
      y: 500,
    },
  },
  {
    id: 50,
    startSec: 383.84,
    mapBg: M_GLOBAL,
    mapOpacity: 0.28,
    camera: "still",
    noFadeIn: true,
    noFadeOut: true,
    tempChartStep: 2,
  },
  {
    id: 51,
    startSec: 394.4,
    mapBg: M_GLOBAL,
    mapOpacity: 0.28,
    camera: "still",
    noFadeIn: true,
    noFadeOut: true,
    tempChartStep: 3,
  },
  {
    id: 52,
    startSec: 402.32,
    mapBg: M_GLOBAL,
    mapOpacity: 0.28,
    camera: "still",
    noFadeIn: true,
    tempChartStep: 4,
  },
  {
    id: 53,
    startSec: 418.24,
    mapBg: M_PLAGUE,
    mapOpacity: 0.58,
    camera: "still",
    noFadeOut: true,
    strings: [{ x0: 1055, y0: 675, x1: 1460, y1: 560, delay: 4 }],
    labels: [
      { x: 1055, y: 725, text: "កំពង់ផែ PELUSIUM (អេហ្ស៊ីប) • 541 AD", size: 24, delay: 4 },
    ],
    photos: [
      {
        src: R_PLAGUE_MIC,
        x: 1480,
        y: 560,
        w: 580,
        h: 390,
        angle: 2.8,
        border: 16,
        labelTop: "បាក់តេរី YERSINIA PESTIS • 541 AD",
        delay: 10,
      },
    ],
  },
  {
    id: 54,
    startSec: 430.34,
    mapBg: M_PLAGUE,
    mapOpacity: 0.58,
    camera: "still",
    noFadeIn: true,
    strings: [
      { x0: 1055, y0: 675, x1: 910, y1: 365, cx: 870, cy: 520, dashed: true, delay: 4 },
    ],
    labels: [
      { x: 1055, y: 725, text: "PELUSIUM (អេហ្ស៊ីប)", size: 24, staticEntry: true },
      { x: 910, y: 315, text: "CONSTANTINOPLE", size: 26, delay: 14 },
    ],
    photos: [
      {
        src: P_PLAGUE,
        x: 1480,
        y: 560,
        w: 580,
        h: 370,
        angle: 2.8,
        border: 16,
        labelTop: "សត្វកណ្ដុរ & ចៃ លើនាវាដឹកធញ្ញជាតិ",
        delay: 8,
      },
    ],
  },
  {
    id: 55,
    startSec: 439.5,
    mapBg: M_PLAGUE,
    mapOpacity: 0.35,
    camera: "in",
    photos: [
      {
        src: P_PLAGUE,
        x: 960,
        y: 540,
        w: 1100,
        h: 640,
        angle: -1.6,
        labelTop: "ជំងឺប៉េស្ត JUSTINIAN  •  សម្លាប់ប្រជាជនចក្រភពរ៉ូមខាងកើត",
        stamp: "35% – 55%",
      },
    ],
  },
  {
    id: 56,
    startSec: 447.86,
    mapBg: M_PLAGUE,
    mapOpacity: 0.32,
    camera: "out",
    photos: [
      {
        src: R_JUSTINIAN,
        x: 560,
        y: 540,
        w: 800,
        h: 500,
        angle: -2.6,
        labelBot: "រូបចម្លាក់ពិតព្រះចៅ JUSTINIAN I (547 AD)",
      },
    ],
    notebooks: [
      {
        x: 1400,
        y: 540,
        w: 660,
        h: 500,
        angle: 2.0,
        header: "ផលប៉ះពាល់ 541 – 543 AD",
        bullets: [
          "ទីក្រុងធំៗស្ងាត់ជ្រងំ",
          "កសិដ្ឋានគ្មានអ្នកដាំដុះ",
          "ប្រាក់ចំណូលពន្ធធ្លាក់ចុះ",
          "!កងទ័ពបាត់បង់កម្លាំងព្រំដែន",
        ],
        delay: 8,
      },
    ],
  },
  {
    id: 57,
    startSec: 459.06,
    mapBg: M_MED,
    mapOpacity: 0.58,
    camera: "in",
    strings: [{ x0: 1030, y0: 360, x1: 1480, y1: 560, dashed: true, delay: 4 }],
    labels: [
      { x: 1030, y: 310, text: "ចក្រភពប៊ីហ្សង់តាំង", size: 26, delay: 4 },
      { x: 1480, y: 510, text: "ចក្រភពពែរ្ស SASSANIAN", size: 26, delay: 14 },
      {
        x: 960,
        y: 900,
        text: "មហាអំណាចទាំងពីរទន់ខ្សោយដល់ឫសគល់ • ផែនទីពិភពលោកផ្លាស់ប្ដូរ",
        size: 28,
        delay: 20,
      },
    ],
    photos: [
      { src: R_WALLS, x: 420, y: 610, w: 500, h: 320, angle: -3.2, border: 14, delay: 10 },
    ],
  },

  // ================= CHAPTER 5 (Beats 58 - 67) =================
  {
    id: 58,
    startSec: 474.12,
    mapBg: M_FRANCE,
    mapOpacity: 0.46,
    camera: "in",
    photos: [
      { src: R_MELLE_COIN, x: 1460, y: 290, w: 500, h: 350, angle: 3.0, border: 16, delay: 6 },
    ],
    headline: {
      main: "សតវត្សរ៍នៃការងើបឡើងវិញ",
      sub: "ជំពូកទី ៥  •  640 – 660 AD  •  ECONOMIC RECOVERY & LESSONS",
      y: 500,
    },
  },
  {
    id: 59,
    startSec: 486.36,
    mapBg: M_FRANCE,
    mapOpacity: 0.28,
    camera: "still",
    noFadeOut: true,
    leadChartStep: 1,
  },
  {
    id: 60,
    startSec: 502.6,
    mapBg: M_FRANCE,
    mapOpacity: 0.28,
    camera: "still",
    noFadeIn: true,
    leadChartStep: 2,
  },
  {
    id: 61,
    startSec: 509.48,
    mapBg: M_FRANCE,
    mapOpacity: 0.56,
    camera: "in",
    strings: [{ x0: 790, y0: 560, x1: 1380, y1: 540, delay: 4 }],
    labels: [{ x: 790, y: 510, text: "MELLE (ប្រទេសបារាំង) • 640–660 AD", size: 24, delay: 4 }],
    photos: [
      {
        src: R_MELLE_COIN,
        x: 1380,
        y: 540,
        w: 660,
        h: 460,
        angle: 2.4,
        labelTop: "កាក់ប្រាក់ពិតផលិតនៅ MELLE (បារាំង)",
        labelBot: "បើកអណ្ដូងរ៉ែប្រាក់ • កាក់មាស → កាក់ប្រាក់",
        delay: 10,
      },
    ],
  },
  {
    id: 62,
    startSec: 517.08,
    mapBg: M_FRANCE,
    mapOpacity: 0.34,
    camera: "out",
    photos: [
      {
        src: P_COINS,
        x: 960,
        y: 540,
        w: 1100,
        h: 640,
        angle: -1.4,
        labelTop: "មនុស្សជាតិចំណាយពេលជាង ១០០ ឆ្នាំ ដើម្បីស្ដារសេដ្ឋកិច្ច",
        stamp: "100+ ឆ្នាំ",
      },
    ],
  },
  {
    id: 63,
    startSec: 523.48,
    camera: "in",
    photos: [
      {
        src: P_GLOBE,
        x: 560,
        y: 540,
        w: 800,
        h: 500,
        angle: -2.6,
        labelTop: "មេរៀនពីឆ្នាំ 536 គ.ស.",
      },
    ],
    notebooks: [
      {
        x: 1400,
        y: 540,
        w: 660,
        h: 480,
        angle: 2.0,
        header: "មេរៀនប្រវត្តិសាស្ត្រ",
        bullets: [
          "អរិយធម៌ដ៏រឹងមាំបំផុត",
          "!នៅតែងាយរងគ្រោះខ្លាំង",
          "ចំពោះការប្រែប្រួលអាកាសធាតុ",
        ],
        delay: 8,
      },
    ],
  },
  {
    id: 64,
    startSec: 534.34,
    mapBg: M_GLOBAL,
    mapOpacity: 0.4,
    camera: "out",
    photos: [
      {
        src: R_ICELAND,
        x: 960,
        y: 540,
        w: 1080,
        h: 630,
        angle: 1.5,
        labelTop: "ភ្នំភ្លើងតែពីរបីកន្លែង  •  គូសផែនទីពិភពលោកឡើងវិញទាំងស្រុង",
      },
    ],
  },
  {
    id: 65,
    startSec: 544.66,
    camera: "in",
    photos: [
      {
        src: R_HAGIA,
        x: 960,
        y: 540,
        w: 1100,
        h: 640,
        angle: -1.2,
        labelTop: "ភាពអត់ធ្មត់ និងសមត្ថភាពងើបឡើងវិញរបស់មនុស្សជាតិ",
      },
    ],
  },
  {
    id: 66,
    startSec: 556.3,
    mapBg: M_GLOBAL,
    mapOpacity: 0.5,
    camera: "pan_r",
    photos: [
      { src: P_COINS, x: 520, y: 540, w: 680, h: 430, angle: -3.0, border: 16 },
    ],
    notebooks: [
      {
        x: 1360,
        y: 540,
        w: 640,
        h: 460,
        angle: 2.0,
        header: "ពិភពលោកសម័យថ្មី",
        bullets: [
          "កសាងទីក្រុងឡើងវិញ",
          "បើកផ្លូវពាណិជ្ជកម្ម",
          "បង្កើតពិភពលោកសម័យថ្មី",
        ],
        delay: 8,
      },
    ],
  },
  {
    id: 67,
    startSec: 564.66,
    camera: "out",
    photos: [
      {
        src: P_COINS,
        x: 960,
        y: 520,
        w: 1080,
        h: 620,
        angle: -1.0,
        labelBot: "ធម្មជាតិតែងតែមានអំណាចធំធេង លើសពីការស្មានរបស់មនុស្ស",
      },
    ],
  },
];
