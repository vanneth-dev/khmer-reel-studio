import * as THREE from "three";
import { staticFile } from "remotion";
import { inkOutline } from "../kit/ink";
import { paintedWood } from "../kit/painted_wood";
import { Sea } from "../kit/sea";
import { applySiteLight } from "../kit/character/paint";
import { mountLights, type Hour, type CharacterLight } from "../examples/pirate_ship/lights";
import { D_SCALE, type PropSpec, type TimeOfDay, type WorldKind } from "./schema";

function boxMesh(w: number, h: number, d: number, color: string): THREE.Mesh {
  const mat = new THREE.MeshStandardMaterial({ color, roughness: 0.78, metalness: 0.05 });
  const mesh = new THREE.Mesh(new THREE.BoxGeometry(w, h, d), mat);
  mesh.castShadow = true;
  mesh.receiveShadow = true;
  return mesh;
}

function cylMesh(rt: number, rb: number, h: number, color: string, seg = 18): THREE.Mesh {
  const mat = new THREE.MeshStandardMaterial({ color, roughness: 0.75, metalness: 0.05 });
  const mesh = new THREE.Mesh(new THREE.CylinderGeometry(rt, rb, h, seg), mat);
  mesh.castShadow = true;
  mesh.receiveShadow = true;
  return mesh;
}

function buildStiltHouse(color = "#8D5A36"): THREE.Group {
  const g = new THREE.Group();
  const postMat = "#5A3821";
  for (const [px, pz] of [
    [-1.4, -1.0],
    [1.4, -1.0],
    [-1.4, 1.0],
    [1.4, 1.0],
    [0, -1.0],
    [0, 1.0],
  ]) {
    const post = cylMesh(0.08, 0.09, 1.65, postMat, 10);
    post.position.set(px, 0.825, pz);
    g.add(post);
  }
  const deck = boxMesh(3.4, 0.14, 2.5, "#744527");
  deck.position.y = 1.65;
  g.add(deck);

  const walls = boxMesh(2.9, 1.6, 2.1, color);
  walls.position.y = 2.5;
  g.add(walls);

  const door = boxMesh(0.62, 1.15, 0.08, "#4A2C18");
  door.position.set(0, 2.28, 1.06);
  g.add(door);

  for (const wx of [-0.95, 0.95]) {
    const win = boxMesh(0.48, 0.52, 0.08, "#3B2314");
    win.position.set(wx, 2.55, 1.06);
    const glow = new THREE.Mesh(
      new THREE.PlaneGeometry(0.36, 0.4),
      new THREE.MeshBasicMaterial({ color: "#FFD27D" })
    );
    glow.position.set(wx, 2.55, 1.105);
    glow.userData.noInk = true;
    g.add(win, glow);
  }

  // Steep traditional Khmer gabled roof
  const roofMat = new THREE.MeshStandardMaterial({ color: "#A84A28", roughness: 0.88 });
  const roofL = new THREE.Mesh(new THREE.BoxGeometry(3.9, 0.14, 1.85), roofMat);
  roofL.position.set(0, 3.78, -0.68);
  roofL.rotation.x = 0.58;
  roofL.castShadow = true;
  const roofR = new THREE.Mesh(new THREE.BoxGeometry(3.9, 0.14, 1.85), roofMat);
  roofR.position.set(0, 3.78, 0.68);
  roofR.rotation.x = -0.58;
  roofR.castShadow = true;
  const ridge = boxMesh(4.0, 0.16, 0.18, "#6E2E17");
  ridge.position.set(0, 4.32, 0);
  g.add(roofL, roofR, ridge);

  // Wooden front ladder/steps
  for (const sx of [-0.26, 0.26]) {
    const rail = boxMesh(0.06, 2.05, 0.08, "#5A3821");
    rail.position.set(sx, 0.82, 1.56);
    rail.rotation.x = -0.45;
    g.add(rail);
  }
  for (let i = 0; i < 5; i++) {
    const step = boxMesh(0.56, 0.05, 0.1, "#8D5A36");
    step.position.set(0, 0.28 + i * 0.3, 1.85 - i * 0.14);
    g.add(step);
  }
  return g;
}

function buildSugarPalm(color = "#2E6F3A"): THREE.Group {
  const g = new THREE.Group();
  const segments = 7;
  const segH = 0.92;
  let y = 0;
  let xOff = 0;
  for (let i = 0; i < segments; i++) {
    const t = i / segments;
    const rt = 0.14 * (1 - t * 0.38);
    const rb = 0.17 * (1 - t * 0.38);
    const seg = cylMesh(rt, rb, segH, i % 2 === 0 ? "#6E5846" : "#5D4939", 10);
    const tilt = Math.sin(t * Math.PI * 0.8) * 0.06;
    xOff += Math.sin(tilt) * segH * 0.5;
    seg.position.set(xOff, y + segH / 2, 0);
    seg.rotation.z = -tilt;
    g.add(seg);
    y += segH * 0.95;
  }

  const crown = new THREE.Group();
  crown.position.set(xOff, y, 0);
  const frondMat = new THREE.MeshStandardMaterial({
    color,
    roughness: 0.86,
    side: THREE.DoubleSide,
  });
  const count = 9;
  for (let i = 0; i < count; i++) {
    const ang = (i / count) * Math.PI * 2;
    const frond = new THREE.Group();
    frond.rotation.y = ang;
    const stem = boxMesh(0.06, 0.05, 1.55, "#4E7A38");
    stem.position.set(0, 0.08, 0.72);
    stem.rotation.x = 0.25 + (i % 3) * 0.18;
    const fan = new THREE.Mesh(new THREE.ConeGeometry(0.46, 0.95, 7), frondMat);
    fan.scale.set(1.2, 1, 0.22);
    fan.position.set(0, -0.18, 1.48);
    fan.rotation.x = Math.PI * 0.62;
    fan.castShadow = true;
    frond.add(stem, fan);
    crown.add(frond);
  }
  g.add(crown);
  return g;
}

function buildOxCart(color = "#8B5732"): THREE.Group {
  const g = new THREE.Group();
  // Cart bed
  const bed = boxMesh(1.35, 0.12, 2.1, color);
  bed.position.y = 0.78;
  const sideL = boxMesh(0.08, 0.52, 2.1, "#704224");
  sideL.position.set(-0.64, 1.06, 0);
  const sideR = sideL.clone();
  sideR.position.x = 0.64;
  g.add(bed, sideL, sideR);

  // Curved bamboo canopy
  const canopyMat = new THREE.MeshStandardMaterial({ color: "#C8A464", roughness: 0.9 });
  const canopy = new THREE.Mesh(
    new THREE.CylinderGeometry(0.72, 0.72, 1.7, 14, 1, false, 0, Math.PI),
    canopyMat
  );
  canopy.rotation.z = Math.PI / 2;
  canopy.rotation.y = Math.PI / 2;
  canopy.position.set(0, 1.28, -0.15);
  canopy.castShadow = true;
  g.add(canopy);

  // Spoked wooden wheels
  for (const wx of [-0.82, 0.82]) {
    const wheel = new THREE.Group();
    wheel.position.set(wx, 0.62, -0.05);
    const rim = new THREE.Mesh(
      new THREE.TorusGeometry(0.6, 0.055, 8, 20),
      new THREE.MeshStandardMaterial({ color: "#52321C", roughness: 0.85 })
    );
    rim.rotation.y = Math.PI / 2;
    rim.castShadow = true;
    wheel.add(rim);
    const hub = cylMesh(0.11, 0.11, 0.18, "#3B2212", 10);
    hub.rotation.z = Math.PI / 2;
    wheel.add(hub);
    for (let i = 0; i < 6; i++) {
      const sp = boxMesh(0.04, 1.16, 0.04, "#6D4325");
      sp.rotation.x = (i / 6) * Math.PI;
      wheel.add(sp);
    }
    g.add(wheel);
  }

  // Twin draft pole + oxen silhouettes
  const yoke = boxMesh(1.5, 0.07, 0.07, "#5A3821");
  yoke.position.set(0, 1.05, 2.2);
  g.add(yoke);
  for (const px of [-0.28, 0.28]) {
    const pole = boxMesh(0.07, 0.07, 1.55, "#5A3821");
    pole.position.set(px, 0.88, 1.52);
    pole.rotation.x = -0.14;
    g.add(pole);
  }
  for (const oxX of [-0.52, 0.52]) {
    const body = boxMesh(0.46, 0.58, 1.05, "#EDE5D8");
    body.position.set(oxX, 0.78, 2.38);
    const head = boxMesh(0.32, 0.34, 0.42, "#EDE5D8");
    head.position.set(oxX, 0.96, 2.98);
    g.add(body, head);
    for (const [lx, lz] of [
      [-0.14, 2.02],
      [0.14, 2.02],
      [-0.14, 2.7],
      [0.14, 2.7],
    ]) {
      const leg = cylMesh(0.055, 0.045, 0.56, "#D8CFC0", 8);
      leg.position.set(oxX + lx, 0.28, lz);
      g.add(leg);
    }
  }
  return g;
}

function buildLotusPond(color = "#3A8EA5"): THREE.Group {
  const g = new THREE.Group();
  const water = new THREE.Mesh(
    new THREE.CircleGeometry(2.6, 28),
    new THREE.MeshStandardMaterial({
      color,
      roughness: 0.14,
      metalness: 0.38,
    })
  );
  water.rotation.x = -Math.PI / 2;
  water.position.y = 0.03;
  water.receiveShadow = true;
  water.userData.noInk = true;
  g.add(water);

  const bank = new THREE.Mesh(
    new THREE.TorusGeometry(2.62, 0.2, 8, 28),
    new THREE.MeshStandardMaterial({ color: "#8E6F4E", roughness: 0.95 })
  );
  bank.rotation.x = Math.PI / 2;
  bank.position.y = 0.02;
  g.add(bank);

  const padPositions: [number, number, number][] = [
    [-0.9, 0.6, 0.42],
    [0.6, 0.85, 0.38],
    [1.15, -0.5, 0.45],
    [-1.2, -0.75, 0.34],
    [0.1, -1.1, 0.4],
    [-0.25, 0.05, 0.36],
  ];
  const padMat = new THREE.MeshStandardMaterial({ color: "#3A8A45", roughness: 0.8 });
  const petalMat = new THREE.MeshStandardMaterial({ color: "#F48FB1", roughness: 0.65 });
  for (let i = 0; i < padPositions.length; i++) {
    const [px, pz, pr] = padPositions[i];
    const pad = new THREE.Mesh(
      new THREE.CylinderGeometry(pr, pr, 0.025, 14, 1, false, 0, Math.PI * 1.85),
      padMat
    );
    pad.position.set(px, 0.05, pz);
    pad.rotation.y = i * 1.3;
    g.add(pad);
    if (i % 2 === 0) {
      const bloom = new THREE.Mesh(new THREE.ConeGeometry(0.16, 0.22, 7), petalMat);
      bloom.rotation.x = Math.PI;
      bloom.position.set(px + 0.08, 0.17, pz);
      g.add(bloom);
    }
  }
  return g;
}

function buildMarketStall(color = "#E04F33"): THREE.Group {
  const g = new THREE.Group();
  const counter = boxMesh(2.2, 0.88, 0.85, "#8C5835");
  counter.position.y = 0.44;
  g.add(counter);
  for (const [px, pz] of [
    [-1.02, -0.36],
    [1.02, -0.36],
    [-1.02, 0.36],
    [1.02, 0.36],
  ]) {
    const post = cylMesh(0.045, 0.05, 2.35, "#4E3422", 8);
    post.position.set(px, 1.175, pz);
    g.add(post);
  }
  const awning = boxMesh(2.5, 0.12, 1.65, color);
  awning.position.set(0, 2.36, 0.08);
  awning.rotation.x = 0.16;
  g.add(awning);

  const glow = new THREE.Mesh(
    new THREE.SphereGeometry(0.13, 10, 10),
    new THREE.MeshBasicMaterial({ color: "#FFE082" })
  );
  glow.position.set(0, 2.02, 0.2);
  glow.userData.noInk = true;
  g.add(glow);

  // Fruit / food trays on counter
  for (let i = 0; i < 3; i++) {
    const tray = boxMesh(
      0.52,
      0.16,
      0.48,
      i === 0 ? "#F59E0B" : i === 1 ? "#22C55E" : "#EF4444"
    );
    tray.position.set(-0.65 + i * 0.65, 0.96, 0.05);
    g.add(tray);
  }
  return g;
}

function buildLanternString(color = "#FF9E44"): THREE.Group {
  const g = new THREE.Group();
  for (const px of [-3.2, 3.2]) {
    const pole = cylMesh(0.06, 0.08, 3.6, "#2D2A32", 8);
    pole.position.set(px, 1.8, 0);
    g.add(pole);
  }
  const cablePts: THREE.Vector3[] = [];
  const count = 7;
  for (let i = 0; i <= 16; i++) {
    const t = i / 16;
    const x = -3.2 + t * 6.4;
    const sag = Math.sin(t * Math.PI) * 0.55;
    cablePts.push(new THREE.Vector3(x, 3.45 - sag, 0));
  }
  const cableGeo = new THREE.TubeGeometry(
    new THREE.CatmullRomCurve3(cablePts),
    20,
    0.02,
    6,
    false
  );
  const cable = new THREE.Mesh(
    cableGeo,
    new THREE.MeshBasicMaterial({ color: "#1F1D24" })
  );
  cable.userData.noInk = true;
  g.add(cable);

  const colors = [color, "#FFD166", "#FF6B6B", "#FF9E44"];
  for (let i = 1; i <= count; i++) {
    const t = i / (count + 1);
    const x = -3.2 + t * 6.4;
    const sag = Math.sin(t * Math.PI) * 0.55;
    const lantern = new THREE.Mesh(
      new THREE.SphereGeometry(0.16, 12, 12),
      new THREE.MeshBasicMaterial({ color: colors[i % colors.length] })
    );
    lantern.scale.set(0.95, 1.25, 0.95);
    lantern.position.set(x, 3.22 - sag, 0);
    lantern.userData.noInk = true;
    g.add(lantern);
  }
  return g;
}

function buildRemork(color = "#1F6FEB"): THREE.Group {
  const g = new THREE.Group();
  const base = boxMesh(1.35, 0.14, 1.9, "#2B303A");
  base.position.y = 0.52;
  const seatBack = boxMesh(1.25, 0.58, 0.12, color);
  seatBack.position.set(0, 0.88, -0.82);
  const seat = boxMesh(1.22, 0.18, 0.52, "#1F2937");
  seat.position.set(0, 0.68, -0.58);
  const roof = boxMesh(1.42, 0.1, 2.0, color);
  roof.position.set(0, 1.85, -0.05);
  g.add(base, seatBack, seat, roof);

  for (const [px, pz] of [
    [-0.64, -0.88],
    [0.64, -0.88],
    [-0.64, 0.82],
    [0.64, 0.82],
  ]) {
    const post = cylMesh(0.035, 0.035, 1.32, "#374151", 8);
    post.position.set(px, 1.2, pz);
    g.add(post);
  }
  for (const wx of [-0.74, 0.74]) {
    const w = cylMesh(0.32, 0.32, 0.14, "#18181B", 16);
    w.rotation.z = Math.PI / 2;
    w.position.set(wx, 0.32, 0);
    g.add(w);
  }
  const hitch = boxMesh(0.14, 0.1, 0.9, "#374151");
  hitch.position.set(0, 0.48, 1.3);
  g.add(hitch);
  return g;
}

function buildProp(spec: PropSpec): THREE.Object3D {
  const g = new THREE.Group();
  const s = spec.scale ?? 1;

  if (spec.type === "desk") {
    const top = boxMesh(1.8, 0.08, 0.9, spec.color ?? "#C68B59");
    top.position.y = 0.74;
    g.add(top);
    for (const [lx, lz] of [[-0.8, -0.36], [0.8, -0.36], [-0.8, 0.36], [0.8, 0.36]]) {
      const leg = boxMesh(0.08, 0.72, 0.08, "#3A3F4B");
      leg.position.set(lx, 0.36, lz);
      g.add(leg);
    }
  } else if (spec.type === "laptop") {
    const base = boxMesh(0.46, 0.025, 0.32, spec.color ?? "#3A4252");
    base.position.y = 0.012;
    const screen = boxMesh(0.46, 0.3, 0.02, "#242A36");
    screen.position.set(0, 0.16, -0.15);
    screen.rotation.x = -0.18;
    const glow = new THREE.Mesh(
      new THREE.PlaneGeometry(0.4, 0.24),
      new THREE.MeshBasicMaterial({ color: "#60A5FA" })
    );
    glow.position.set(0, 0.16, -0.138);
    glow.rotation.x = -0.18;
    glow.userData.noInk = true;
    g.add(base, screen, glow);
  } else if (spec.type === "coffee") {
    const cup = cylMesh(0.065, 0.05, 0.16, spec.color ?? "#F7F3EC", 14);
    cup.position.y = 0.08;
    const lid = cylMesh(0.072, 0.072, 0.024, "#2B2D36", 14);
    lid.position.y = 0.17;
    g.add(cup, lid);
  } else if (spec.type === "server") {
    const rack = boxMesh(0.85, 2.0, 0.75, spec.color ?? "#252B3B");
    rack.position.y = 1.0;
    g.add(rack);
    for (let i = 0; i < 4; i++) {
      const led = new THREE.Mesh(
        new THREE.BoxGeometry(0.12, 0.04, 0.02),
        new THREE.MeshBasicMaterial({ color: i === 0 ? "#EF4444" : "#22C55E" })
      );
      led.position.set(-0.22 + i * 0.12, 1.55 - i * 0.25, 0.385);
      led.userData.noInk = true;
      g.add(led);
    }
  } else if (spec.type === "barrel") {
    const body = cylMesh(0.36, 0.34, 0.92, spec.color ?? "#9E6338", 16);
    body.position.y = 0.46;
    const hoop1 = cylMesh(0.375, 0.375, 0.06, "#363A45", 16);
    hoop1.position.y = 0.22;
    const hoop2 = hoop1.clone();
    hoop2.position.y = 0.72;
    g.add(body, hoop1, hoop2);
  } else if (spec.type === "crate") {
    const box = boxMesh(0.75, 0.75, 0.75, spec.color ?? "#B87A44");
    box.position.y = 0.375;
    g.add(box);
  } else if (spec.type === "table") {
    const top = cylMesh(0.55, 0.55, 0.06, spec.color ?? "#D8A56B", 20);
    top.position.y = 0.76;
    const post = cylMesh(0.06, 0.07, 0.74, "#2F3542", 12);
    post.position.y = 0.37;
    g.add(top, post);
  } else if (spec.type === "chair") {
    const seat = boxMesh(0.46, 0.06, 0.46, spec.color ?? "#4A5568");
    seat.position.y = 0.46;
    const back = boxMesh(0.46, 0.5, 0.06, spec.color ?? "#4A5568");
    back.position.set(0, 0.72, -0.2);
    g.add(seat, back);
  } else if (spec.type === "tree") {
    const trunk = cylMesh(0.14, 0.22, 1.5, "#7A4F2B", 12);
    trunk.position.y = 0.75;
    const crown = new THREE.Mesh(
      new THREE.IcosahedronGeometry(0.95, 1),
      new THREE.MeshStandardMaterial({ color: spec.color ?? "#3F9B54", roughness: 0.85 })
    );
    crown.position.y = 2.0;
    crown.castShadow = true;
    g.add(trunk, crown);
  } else if (spec.type === "lamp") {
    const pole = cylMesh(0.05, 0.07, 2.8, "#2C3440", 10);
    pole.position.y = 1.4;
    const bulb = new THREE.Mesh(
      new THREE.SphereGeometry(0.16, 12, 12),
      new THREE.MeshBasicMaterial({ color: "#FFF0B8" })
    );
    bulb.position.y = 2.85;
    bulb.userData.noInk = true;
    g.add(pole, bulb);
  } else if (spec.type === "stilt_house") {
    g.add(buildStiltHouse(spec.color));
  } else if (spec.type === "sugar_palm") {
    g.add(buildSugarPalm(spec.color));
  } else if (spec.type === "ox_cart") {
    g.add(buildOxCart(spec.color));
  } else if (spec.type === "lotus_pond") {
    g.add(buildLotusPond(spec.color));
  } else if (spec.type === "market_stall") {
    g.add(buildMarketStall(spec.color));
  } else if (spec.type === "lantern_string") {
    g.add(buildLanternString(spec.color));
  } else if (spec.type === "remork") {
    g.add(buildRemork(spec.color));
  }

  g.position.set(spec.pos[0], spec.y ?? 0, spec.pos[1]);
  g.rotation.y = spec.rotY ?? 0;
  g.scale.setScalar(s);
  return g;
}

export interface StudioWorld {
  chars: THREE.Group;
  load: () => Promise<void>;
  update: (
    f: number,
    cam: THREE.PerspectiveCamera,
    timeOfDay: TimeOfDay
  ) => { character: CharacterLight };
  siteLight: (obj: THREE.Object3D, e: { character: CharacterLight }) => void;
}

export function mountStudioWorld(
  scene: THREE.Scene,
  gl: THREE.WebGLRenderer,
  worldKind: WorldKind,
  props: PropSpec[]
): StudioWorld {
  gl.toneMapping = THREE.NeutralToneMapping;
  gl.toneMappingExposure = 1.0;

  const lights = mountLights(scene, gl);
  const envGroup = new THREE.Group();
  scene.add(envGroup);

  const woodMat = paintedWood({
    base: "#D4A36A",
    width: 0.24,
    metres: 2.0,
    grain: 0.8,
    seam: "#5A3D26",
  });

  let sea: Sea | null = null;

  if (worldKind === "deck") {
    const deck = new THREE.Mesh(new THREE.BoxGeometry(8, 0.4, 10), woodMat);
    deck.position.y = -0.2;
    deck.receiveShadow = true;
    envGroup.add(deck);
    const rail = boxMesh(8, 0.85, 0.22, "#8E4B2E");
    rail.position.set(0, 0.42, -3.2);
    envGroup.add(rail);
    sea = new Sea(scene);
  } else if (worldKind === "office") {
    const floor = new THREE.Mesh(new THREE.BoxGeometry(18, 0.2, 18), woodMat);
    floor.position.y = -0.1;
    floor.receiveShadow = true;
    floor.userData.noInk = true;
    envGroup.add(floor);

    const backWall = boxMesh(12, 5.2, 0.25, "#EAE4D7");
    backWall.position.set(0, 2.6, -3.4);
    const trim = boxMesh(12, 0.24, 0.3, "#4A3F35");
    trim.position.set(0, 0.12, -3.35);
    const winFrame = boxMesh(2.8, 1.8, 0.18, "#3B4252");
    winFrame.position.set(1.8, 2.35, -3.24);
    const winGlass = new THREE.Mesh(
      new THREE.PlaneGeometry(2.5, 1.5),
      new THREE.MeshBasicMaterial({ color: "#93C5FD" })
    );
    winGlass.position.set(1.8, 2.35, -3.14);
    winGlass.userData.noInk = true;
    envGroup.add(backWall, trim, winFrame, winGlass);
  } else if (worldKind === "cafe") {
    const floor = new THREE.Mesh(
      new THREE.PlaneGeometry(22, 22),
      new THREE.MeshStandardMaterial({ color: "#D6CFC2", roughness: 0.88 })
    );
    floor.rotation.x = -Math.PI / 2;
    floor.receiveShadow = true;
    floor.userData.noInk = true;
    envGroup.add(floor);

    const wall = boxMesh(10, 4.4, 0.3, "#F2DFC4");
    wall.position.set(0, 2.2, -3.5);
    const awning = boxMesh(8.5, 0.18, 1.8, "#D9483B");
    awning.position.set(0, 3.1, -2.5);
    awning.rotation.x = 0.22;
    envGroup.add(wall, awning);
  } else if (worldKind === "park") {
    const grass = new THREE.Mesh(
      new THREE.PlaneGeometry(40, 40),
      new THREE.MeshStandardMaterial({ color: "#68B665", roughness: 0.92 })
    );
    grass.rotation.x = -Math.PI / 2;
    grass.receiveShadow = true;
    grass.userData.noInk = true;
    const path = new THREE.Mesh(
      new THREE.PlaneGeometry(4.2, 24),
      new THREE.MeshStandardMaterial({ color: "#DFD5C3", roughness: 0.88 })
    );
    path.rotation.x = -Math.PI / 2;
    path.position.y = 0.01;
    path.receiveShadow = true;
    path.userData.noInk = true;
    envGroup.add(grass, path);
  } else if (worldKind === "cambodia_village") {
    // Golden rice fields stretching toward the horizon
    const riceField = new THREE.Mesh(
      new THREE.PlaneGeometry(120, 120),
      new THREE.MeshStandardMaterial({ color: "#B8A944", roughness: 0.94 })
    );
    riceField.rotation.x = -Math.PI / 2;
    riceField.receiveShadow = true;
    riceField.userData.noInk = true;
    envGroup.add(riceField);

    // Classic Cambodian red laterite dirt road
    const road = new THREE.Mesh(
      new THREE.PlaneGeometry(4.6, 80),
      new THREE.MeshStandardMaterial({ color: "#BA6440", roughness: 0.92 })
    );
    road.rotation.x = -Math.PI / 2;
    road.position.set(0, 0.012, -14);
    road.receiveShadow = true;
    road.userData.noInk = true;
    envGroup.add(road);

    // Distant village backdrop props (always framing the road)
    const defaultVillageProps: PropSpec[] = [
      { type: "sugar_palm", pos: [-4.6, -5.8], scale: 1.05 },
      { type: "sugar_palm", pos: [5.2, -7.2], scale: 1.15 },
      { type: "sugar_palm", pos: [-7.5, -13.5], scale: 0.95 },
      { type: "sugar_palm", pos: [7.8, -14.8], scale: 1.1 },
      { type: "stilt_house", pos: [-5.4, -7.4], rotY: 0.38, scale: 0.9 },
      { type: "stilt_house", pos: [5.9, -9.8], rotY: -0.42, scale: 0.85 },
      { type: "lotus_pond", pos: [-5.2, -2.5], scale: 0.72 },
    ];
    for (const dp of defaultVillageProps) {
      envGroup.add(buildProp(dp));
    }
  } else if (worldKind === "cambodia_night_market") {
    // Siem Reap riverside promenade
    const road = new THREE.Mesh(
      new THREE.PlaneGeometry(18, 60),
      new THREE.MeshStandardMaterial({ color: "#3A3945", roughness: 0.85 })
    );
    road.rotation.x = -Math.PI / 2;
    road.receiveShadow = true;
    road.userData.noInk = true;
    envGroup.add(road);

    // Reflective riverside water strip on the right
    const river = new THREE.Mesh(
      new THREE.PlaneGeometry(24, 60),
      new THREE.MeshStandardMaterial({
        color: "#1B3352",
        roughness: 0.14,
        metalness: 0.45,
      })
    );
    river.rotation.x = -Math.PI / 2;
    river.position.set(16, 0.02, 0);
    river.userData.noInk = true;
    envGroup.add(river);

    const defaultMarketProps: PropSpec[] = [
      { type: "market_stall", pos: [-3.8, -4.2], rotY: 0.42, color: "#D9483B" },
      { type: "market_stall", pos: [-3.9, -8.2], rotY: 0.42, color: "#2B8A3E" },
      { type: "market_stall", pos: [3.9, -5.6], rotY: -0.42, color: "#E67700" },
      { type: "lantern_string", pos: [0, -2.8] },
      { type: "lantern_string", pos: [0, -7.2] },
    ];
    for (const dp of defaultMarketProps) {
      envGroup.add(buildProp(dp));
    }
  } else {
    const floor = new THREE.Mesh(
      new THREE.PlaneGeometry(24, 24),
      new THREE.MeshStandardMaterial({ color: "#EAE6DF", roughness: 0.85 })
    );
    floor.rotation.x = -Math.PI / 2;
    floor.receiveShadow = true;
    floor.userData.noInk = true;
    envGroup.add(floor);
  }

  for (const p of props) {
    envGroup.add(buildProp(p));
  }

  inkOutline(envGroup, { width: 0.014 });

  const chars = new THREE.Group();
  chars.scale.setScalar(D_SCALE);
  scene.add(chars);

  return {
    chars,
    load: async () => {
      await lights.load((h) =>
        staticFile(
          h === "afternoon"
            ? "sky/kloppenheim_06_puresky_2k.hdr"
            : h === "night"
            ? "sky/rogland_moonlit_night_2k.hdr"
            : "sky/spruit_sunrise_2k.hdr"
        )
      );
    },
    update: (f, cam, timeOfDay) => {
      scene.userData.camera = cam;
      const isGolden = timeOfDay === "golden_hour";
      const e = isGolden
        ? lights.blend("dawn", "afternoon", 0.35)
        : lights.blend(timeOfDay as Hour, timeOfDay as Hour, 0);
      gl.toneMappingExposure = isGolden ? e.expo * 1.05 : e.expo;

      if (isGolden) {
        scene.fog = new THREE.FogExp2("#F6A45B", 0.022);
      } else if (timeOfDay === "night" || worldKind === "cambodia_night_market") {
        scene.fog = new THREE.FogExp2("#161D36", 0.024);
      } else {
        scene.fog = null;
      }

      if (sea) {
        sea.update(f / 30, cam, { sun: e.sun, sunCol: e.sunCol, ...e.sea });
      }
      return { character: e.character };
    },
    siteLight: (obj, e) => {
      applySiteLight(obj, {
        color: e.character.color,
        ambient: e.character.ambient,
        lamps: e.character.lamps,
      });
    },
  };
}
