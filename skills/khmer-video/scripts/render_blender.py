#!/usr/bin/env python3
"""
Blender 3D / 2.5D Universal Scene Renderer for Khmer Reel Studio.

Works both:
  1. Headlessly via CLI:
     blender -b --python skills/khmer-video/scripts/render_blender.py -- \
       --project studio/projects/general/chet-neng-sunset-walk
  2. Inside Antigravity Blender MCP (execute_blender_code):
     exec(open("skills/khmer-video/scripts/render_blender.py").read())
     build_and_render("studio/projects/general/chet-neng-sunset-walk")

Reads storyboard.json + timings.json from the project folder and renders
silent 30fps video to <project>/cache/blender_raw.mp4 (never renders Khmer
text inside Blender 3D text objects — Khmer captions/badges are composited
in CoreText/HarfBuzz/FFmpeg afterward).
"""

import json
import math
import os
import sys
from pathlib import Path

try:
    import bpy
    from mathutils import Euler, Vector
except ImportError:
    bpy = None


def hex_to_rgba(hex_str: str, alpha: float = 1.0):
    h = (hex_str or "#FFFFFF").strip().lstrip("#")
    if len(h) == 3:
        h = "".join(c * 2 for c in h)
    r = int(h[0:2], 16) / 255.0
    g = int(h[2:4], 16) / 255.0
    b = int(h[4:6], 16) / 255.0
    # sRGB -> linear approximation for Blender Principled BSDF
    return (r ** 2.2, g ** 2.2, b ** 2.2, alpha)


def make_mat(name: str, color_hex: str, roughness: float = 0.6, metallic: float = 0.0, emission_strength: float = 0.0):
    mat = bpy.data.materials.new(name=name)
    mat.use_nodes = True
    nt = mat.node_tree
    bsdf = nt.nodes.get("Principled BSDF")
    rgba = hex_to_rgba(color_hex)
    bsdf.inputs["Base Color"].default_value = rgba
    bsdf.inputs["Roughness"].default_value = roughness
    bsdf.inputs["Metallic"].default_value = metallic
    if emission_strength > 0.0:
        if "Emission Color" in bsdf.inputs:
            bsdf.inputs["Emission Color"].default_value = rgba
            bsdf.inputs["Emission Strength"].default_value = emission_strength
        elif "Emission" in bsdf.inputs:
            bsdf.inputs["Emission"].default_value = rgba
            bsdf.inputs["Emission Strength"].default_value = emission_strength
    return mat


def clear_scene():
    bpy.ops.wm.read_factory_settings(use_empty=True)


def setup_render(aspect: str, fps: int, total_frames: int, out_path: str, preview_frame=None):
    scene = bpy.context.scene
    # Prefer EEVEE Next (Blender 4.2+), fallback to BLENDER_EEVEE
    try:
        scene.render.engine = "BLENDER_EEVEE_NEXT"
    except Exception:
        scene.render.engine = "BLENDER_EEVEE"

    if hasattr(scene, "eevee"):
        scene.eevee.taa_render_samples = 24
        if hasattr(scene.eevee, "use_gtao"):
            scene.eevee.use_gtao = True
        if hasattr(scene.eevee, "use_bloom"):
            scene.eevee.use_bloom = True

    if aspect == "16:9":
        w, h = 1920, 1080
    elif aspect == "1:1":
        w, h = 1080, 1080
    else:
        w, h = 1080, 1920

    scene.render.resolution_x = w
    scene.render.resolution_y = h
    scene.render.resolution_percentage = 100
    scene.render.fps = fps
    scene.frame_start = 0
    scene.frame_end = max(1, total_frames - 1)
    scene.view_settings.view_transform = "AgX" if "AgX" in [i.identifier for i in scene.view_settings.bl_rna.properties["view_transform"].enum_items] else "Filmic"

    if preview_frame is not None:
        scene.render.image_settings.file_format = "PNG"
        scene.render.filepath = out_path
    else:
        scene.render.image_settings.file_format = "FFMPEG"
        scene.render.ffmpeg.format = "MPEG4"
        scene.render.ffmpeg.codec = "H264"
        scene.render.ffmpeg.constant_rate_factor = "HIGH"
        scene.render.ffmpeg.ffmpeg_preset = "GOOD"
        scene.render.ffmpeg.audio_codec = "NONE"
        scene.render.filepath = out_path


def add_box(name, loc, scale, mat, rot=(0, 0, 0), parent=None):
    bpy.ops.mesh.primitive_cube_add(size=1.0, location=loc, rotation=rot)
    obj = bpy.context.active_object
    obj.name = name
    obj.scale = scale
    obj.data.materials.append(mat)
    if parent:
        obj.parent = parent
    return obj


def add_cyl(name, loc, radius, depth, mat, rot=(0, 0, 0), parent=None, verts=16):
    bpy.ops.mesh.primitive_cylinder_add(vertices=verts, radius=radius, depth=depth, location=loc, rotation=rot)
    obj = bpy.context.active_object
    obj.name = name
    obj.data.materials.append(mat)
    if parent:
        obj.parent = parent
    return obj


def add_sphere(name, loc, radius, mat, scale=(1, 1, 1), parent=None):
    bpy.ops.mesh.primitive_uv_sphere_add(segments=20, ring_count=12, radius=radius, location=loc)
    obj = bpy.context.active_object
    obj.name = name
    obj.scale = scale
    obj.data.materials.append(mat)
    if parent:
        obj.parent = parent
    return obj


def build_cambodia_village():
    """Build procedural 3D Cambodian golden-hour village set."""
    mat_road = make_mat("LateriteRoad", "#BA6440", roughness=0.92)
    mat_rice = make_mat("RicePaddy", "#9AA33A", roughness=0.88)
    mat_grass = make_mat("VillageGrass", "#5B7A35", roughness=0.90)
    mat_wood = make_mat("KhmerWood", "#6B4423", roughness=0.78)
    mat_wood_dark = make_mat("KhmerWoodDark", "#4A2E16", roughness=0.82)
    mat_roof = make_mat("ThatchRoof", "#8C6D3F", roughness=0.95)
    mat_window_glow = make_mat("WindowGlow", "#FFB84D", roughness=0.2, emission_strength=3.5)
    mat_palm_trunk = make_mat("PalmTrunk", "#6E5844", roughness=0.92)
    mat_palm_leaf = make_mat("PalmLeaf", "#2E5E2A", roughness=0.65)
    mat_water = make_mat("LotusWater", "#2A6B6E", roughness=0.08, metallic=0.1)
    mat_lotus = make_mat("LotusPink", "#F472B6", roughness=0.45)

    # Wide rice paddy terrain
    bpy.ops.mesh.primitive_plane_add(size=80.0, location=(0, 8.0, -0.02))
    ground = bpy.context.active_object
    ground.name = "RicePaddies"
    ground.data.materials.append(mat_rice)

    # Red laterite dirt road running into the horizon (Y axis = depth)
    add_box("LateriteRoad", (0, 8.0, 0.0), (3.4, 65.0, 0.06), mat_road)
    add_box("RoadEdgeL", (-2.1, 8.0, 0.02), (0.9, 65.0, 0.08), mat_grass)
    add_box("RoadEdgeR", (2.1, 8.0, 0.02), (0.9, 65.0, 0.08), mat_grass)

    # Lotus pond on the right side
    add_cyl("LotusPond", (5.8, 7.5, 0.01), 2.4, 0.04, mat_water, verts=28)
    for lx, ly in [(5.2, 6.8), (6.3, 7.4), (5.5, 8.2), (6.1, 6.6)]:
        add_cyl(f"LotusPad_{lx}", (lx, ly, 0.04), 0.28, 0.02, mat_palm_leaf, verts=12)
        add_sphere(f"LotusFlower_{lx}", (lx, ly, 0.11), 0.12, mat_lotus, scale=(1.0, 1.0, 0.7))

    # Procedural Khmer Stilt Houses (Left & Right)
    def build_stilt_house(name, x, y, rot_z=0.0, scale=1.0):
        root = bpy.data.objects.new(name, None)
        bpy.context.collection.objects.link(root)
        root.location = (x, y, 0.0)
        root.rotation_euler = (0, 0, rot_z)
        root.scale = (scale, scale, scale)
        # 6 stilts
        for sx in (-1.3, 0.0, 1.3):
            for sy in (-1.1, 1.1):
                add_cyl(f"{name}_stilt", (sx, sy, 0.75), 0.09, 1.5, mat_wood_dark, parent=root, verts=8)
        # Floor deck + walls
        add_box(f"{name}_floor", (0, 0, 1.52), (3.1, 2.7, 0.14), mat_wood_dark, parent=root)
        add_box(f"{name}_walls", (0, 0, 2.35), (2.7, 2.3, 1.55), mat_wood, parent=root)
        # Glowing windows
        add_box(f"{name}_win1", (-0.65, -1.16, 2.45), (0.55, 0.05, 0.55), mat_window_glow, parent=root)
        add_box(f"{name}_win2", (0.65, -1.16, 2.45), (0.55, 0.05, 0.55), mat_window_glow, parent=root)
        # Pitched roof (2 angled planes)
        add_box(f"{name}_roofL", (-0.82, 0, 3.55), (2.1, 3.1, 0.12), mat_roof, rot=(0, 0.55, 0), parent=root)
        add_box(f"{name}_roofR", (0.82, 0, 3.55), (2.1, 3.1, 0.12), mat_roof, rot=(0, -0.55, 0), parent=root)

    build_stilt_house("StiltHouse_L1", -4.8, 5.2, rot_z=0.35, scale=0.95)
    build_stilt_house("StiltHouse_R1", 5.1, 12.5, rot_z=-0.42, scale=1.0)
    build_stilt_house("StiltHouse_Far", -4.2, 18.0, rot_z=0.18, scale=0.9)

    # Procedural Sugar Palms (ដើមត្នោត)
    def build_sugar_palm(name, x, y, height=6.5, lean=0.08):
        root = bpy.data.objects.new(name, None)
        bpy.context.collection.objects.link(root)
        root.location = (x, y, 0.0)
        segs = 6
        seg_h = height / segs
        for i in range(segs):
            z = (i + 0.5) * seg_h
            ox = math.sin(i * 0.35) * lean * i
            r = max(0.11, 0.24 - i * 0.02)
            add_cyl(f"{name}_t{i}", (ox, 0, z), r, seg_h + 0.06, mat_palm_trunk, rot=(0, lean * 0.4, 0), parent=root, verts=10)
        top_x = math.sin((segs - 1) * 0.35) * lean * (segs - 1)
        for a in range(7):
            ang = a * (2 * math.pi / 7.0)
            fx = top_x + math.cos(ang) * 0.95
            fy = math.sin(ang) * 0.95
            add_box(f"{name}_f{a}", (fx, fy, height - 0.1), (1.9, 0.42, 0.06), mat_palm_leaf, rot=(0.35 * math.sin(ang), -0.35 * math.cos(ang), ang), parent=root)

    for idx, (px, py, ph, pl) in enumerate([
        (-2.9, 3.8, 6.2, 0.07),
        (3.1, 4.4, 6.8, -0.06),
        (-3.6, 10.5, 7.2, 0.09),
        (3.9, 14.2, 6.5, -0.08),
        (-1.8, 22.0, 7.5, 0.05),
        (2.4, 24.0, 7.0, -0.05),
    ]):
        build_sugar_palm(f"SugarPalm_{idx}", px, py, ph, pl)

    # Ox-Cart prop
    ox_root = bpy.data.objects.new("OxCart", None)
    bpy.context.collection.objects.link(ox_root)
    ox_root.location = (2.6, 3.8, 0.0)
    ox_root.rotation_euler = (0, 0, -0.55)
    add_box("OxCart_Bed", (0, 0, 0.65), (1.1, 1.8, 0.35), mat_wood, parent=ox_root)
    add_cyl("OxCart_WheelL", (-0.65, 0, 0.55), 0.55, 0.1, mat_wood_dark, rot=(0, math.pi / 2, 0), parent=ox_root)
    add_cyl("OxCart_WheelR", (0.65, 0, 0.55), 0.55, 0.1, mat_wood_dark, rot=(0, math.pi / 2, 0), parent=ox_root)

    # Cambodian Remork prop (teal #0F766E)
    mat_teal = make_mat("RemorkTeal", "#0F766E", roughness=0.35, metallic=0.25)
    mat_tire = make_mat("TireBlack", "#1E293B", roughness=0.85)
    mat_canopy = make_mat("RemorkCanopy", "#F59E0B", roughness=0.55)
    remork = bpy.data.objects.new("Remork", None)
    bpy.context.collection.objects.link(remork)
    remork.location = (-2.6, 5.8, 0.0)
    remork.rotation_euler = (0, 0, 0.45)
    add_box("Remork_Body", (0, 0, 0.62), (1.15, 1.65, 0.65), mat_teal, parent=remork)
    add_box("Remork_Roof", (0, 0, 1.65), (1.25, 1.8, 0.08), mat_canopy, parent=remork)
    for cx in (-0.55, 0.55):
        for cy in (-0.75, 0.75):
            add_cyl(f"Remork_Post_{cx}_{cy}", (cx, cy, 1.25), 0.03, 0.8, mat_tire, parent=remork, verts=8)
    add_cyl("Remork_WheelL", (-0.65, -0.2, 0.35), 0.35, 0.12, mat_tire, rot=(0, math.pi / 2, 0), parent=remork)
    add_cyl("Remork_WheelR", (0.65, -0.2, 0.35), 0.35, 0.12, mat_tire, rot=(0, math.pi / 2, 0), parent=remork)


def build_character(spec: dict):
    """Build stylized 3D/2.5D character rig (po_sok or a_mao) with authentic Khmer outfit."""
    cid = spec["id"]
    root = bpy.data.objects.new(f"Char_{cid}", None)
    bpy.context.collection.objects.link(root)

    mat_skin = make_mat(f"{cid}_Skin", "#D49B6A", roughness=0.55)
    mat_shirt = make_mat(f"{cid}_Shirt", spec.get("shirt", "#1D4ED8"), roughness=0.65)
    mat_pants = make_mat(f"{cid}_Pants", "#334155", roughness=0.8)
    mat_accent = make_mat(f"{cid}_Accent", spec.get("accent", "#F59E0B"), roughness=0.5)
    mat_hat = make_mat(f"{cid}_Hat", spec.get("hatColor", "#0F766E"), roughness=0.7)
    mat_hair = make_mat(f"{cid}_Hair", spec.get("hairColor", "#1F1B18"), roughness=0.75)
    mat_eye = make_mat(f"{cid}_Eye", "#0F172A", roughness=0.1)

    # Legs
    add_cyl(f"{cid}_LegL", (-0.14, 0, 0.38), 0.10, 0.76, mat_pants, parent=root)
    add_cyl(f"{cid}_LegR", (0.14, 0, 0.38), 0.10, 0.76, mat_pants, parent=root)
    # Torso
    add_cyl(f"{cid}_Torso", (0, 0, 1.05), 0.27, 0.68, mat_shirt, parent=root)
    # Arms
    arm_l = add_cyl(f"{cid}_ArmL", (-0.34, 0, 1.08), 0.08, 0.54, mat_shirt, rot=(0, 0.22, 0), parent=root)
    arm_r = add_cyl(f"{cid}_ArmR", (0.34, 0, 1.08), 0.08, 0.54, mat_shirt, rot=(0, -0.22, 0), parent=root)
    # Head
    add_sphere(f"{cid}_Head", (0, 0, 1.62), 0.26, mat_skin, parent=root)
    # Eyes (facing -Y toward camera)
    add_sphere(f"{cid}_EyeL", (-0.09, -0.23, 1.66), 0.032, mat_eye, parent=root)
    add_sphere(f"{cid}_EyeR", (0.09, -0.23, 1.66), 0.032, mat_eye, parent=root)

    # Hair / Mustache
    add_sphere(f"{cid}_HairCap", (0, 0.04, 1.72), 0.25, mat_hair, scale=(1.02, 0.95, 0.72), parent=root)
    if spec.get("mustache"):
        add_box(f"{cid}_Mustache", (0, -0.25, 1.54), (0.16, 0.04, 0.04), mat_hair, parent=root)

    # Signature Khmer accessories
    if spec.get("hat") == "krama":
        # Teal/gold krama scarf wrapped around neck
        bpy.ops.mesh.primitive_torus_add(major_radius=0.22, minor_radius=0.065, location=(0, 0, 1.38))
        krama = bpy.context.active_object
        krama.name = f"{cid}_Krama"
        krama.data.materials.append(mat_hat)
        krama.parent = root
        add_box(f"{cid}_KramaTail", (0.14, -0.20, 1.18), (0.11, 0.05, 0.36), mat_accent, rot=(0.15, 0, 0.1), parent=root)
    elif spec.get("hat") == "straw":
        # Cambodian conical/wide straw hat
        add_cyl(f"{cid}_HatBrim", (0, 0, 1.83), 0.44, 0.04, mat_hat, parent=root, verts=24)
        bpy.ops.mesh.primitive_cone_add(vertices=24, radius1=0.26, radius2=0.06, depth=0.24, location=(0, 0, 1.96))
        crown = bpy.context.active_object
        crown.name = f"{cid}_HatCrown"
        crown.data.materials.append(mat_hat)
        crown.parent = root

    return root, arm_l, arm_r


def setup_world_and_lights(scenes: list, fps: int):
    """Create Sun + Sky fill + World shader with keyframed afternoon -> golden_hour -> night."""
    scene = bpy.context.scene
    world = bpy.data.worlds.new("KhmerSky")
    scene.world = world
    world.use_nodes = True
    bg = world.node_tree.nodes.get("Background")

    # Sun light
    sun_data = bpy.data.lights.new(name="SunLight", type="SUN")
    sun_obj = bpy.data.objects.new(name="SunLight", object_data=sun_data)
    bpy.context.collection.objects.link(sun_obj)

    # Cool fill light
    fill_data = bpy.data.lights.new(name="SkyFill", type="AREA")
    fill_data.size = 10.0
    fill_obj = bpy.data.objects.new(name="SkyFill", object_data=fill_data)
    fill_obj.location = (-3.0, -5.0, 6.0)
    fill_obj.rotation_euler = (math.radians(45), 0, math.radians(-20))
    bpy.context.collection.objects.link(fill_obj)

    presets = {
        "afternoon": {
            "sky": hex_to_rgba("#87CEEB"),
            "sky_str": 1.1,
            "sun_col": hex_to_rgba("#FFF3D6")[:3],
            "sun_ene": 4.0,
            "sun_rot": (math.radians(52), math.radians(15), math.radians(-35)),
            "fill_ene": 180.0,
        },
        "golden_hour": {
            "sky": hex_to_rgba("#F69C53"),
            "sky_str": 1.0,
            "sun_col": hex_to_rgba("#FF9E4A")[:3],
            "sun_ene": 5.2,
            "sun_rot": (math.radians(76), math.radians(8), math.radians(-55)),
            "fill_ene": 110.0,
        },
        "night": {
            "sky": hex_to_rgba("#121B36"),
            "sky_str": 0.45,
            "sun_col": hex_to_rgba("#6E8EC4")[:3],
            "sun_ene": 1.1,
            "sun_rot": (math.radians(60), math.radians(10), math.radians(40)),
            "fill_ene": 65.0,
        },
    }

    for sc in scenes:
        tod = sc.get("timeOfDay", "golden_hour")
        p = presets.get(tod, presets["golden_hour"])
        f0 = int(round(sc["startSec"] * fps))
        bg.inputs["Color"].default_value = p["sky"]
        bg.inputs["Color"].keyframe_insert("default_value", frame=f0)
        bg.inputs["Strength"].default_value = p["sky_str"]
        bg.inputs["Strength"].keyframe_insert("default_value", frame=f0)

        sun_data.color = p["sun_col"]
        sun_data.keyframe_insert("color", frame=f0)
        sun_data.energy = p["sun_ene"]
        sun_data.keyframe_insert("energy", frame=f0)
        sun_obj.rotation_euler = p["sun_rot"]
        sun_obj.keyframe_insert("rotation_euler", frame=f0)

        fill_data.energy = p["fill_ene"]
        fill_data.keyframe_insert("energy", frame=f0)


def setup_camera_and_animation(storyboard: dict, timings: dict, chars: dict):
    fps = int(timings.get("fps", storyboard.get("fps", 30)))
    cam_data = bpy.data.cameras.new("MainCamera")
    cam_data.lens = 38.0
    cam_data.dof.use_dof = True
    cam_data.dof.focus_distance = 5.5
    cam_data.dof.aperture_fstop = 4.0
    cam_obj = bpy.data.objects.new("MainCamera", cam_data)
    bpy.context.collection.objects.link(cam_obj)
    bpy.context.scene.camera = cam_obj

    # Camera target empty for smooth look-at
    target = bpy.data.objects.new("CameraTarget", None)
    bpy.context.collection.objects.link(target)
    track = cam_obj.constraints.new(type="TRACK_TO")
    track.target = target
    track.track_axis = "TRACK_NEGATIVE_Z"
    track.up_axis = "UP_Y"

    cam_presets = {
        "wide": (0.0, -5.8, 2.3),
        "medium": (0.0, -4.4, 1.85),
        "push_in": (0.0, -4.8, 1.9),
        "closeup": (0.0, -3.1, 1.65),
    }

    for sc in storyboard.get("scenes", []):
        f0 = int(round(sc["startSec"] * fps))
        f1 = max(f0 + 1, int(round(sc["endSec"] * fps)) - 1)
        cam_info = sc.get("camera", {})
        preset = cam_info.get("preset", "medium")
        focus = cam_info.get("focus", [0.0, 0.0])
        base_cam = cam_presets.get(preset, cam_presets["medium"])

        # Camera start & subtle push-in end
        cam_obj.location = (base_cam[0] + focus[0] * 0.6, base_cam[1], base_cam[2])
        cam_obj.keyframe_insert("location", frame=f0)
        end_y = base_cam[1] + (0.95 if preset == "push_in" else 0.25)
        cam_obj.location = (base_cam[0] + focus[0] * 0.6, end_y, base_cam[2] - 0.08)
        cam_obj.keyframe_insert("location", frame=f1)

        target.location = (focus[0], 0.5, 1.25)
        target.keyframe_insert("location", frame=f0)
        target.keyframe_insert("location", frame=f1)

        # Hide characters not in this scene, animate active ones
        active_ids = {c["id"] for c in sc.get("characters", [])}
        for cid, (root, arm_l, arm_r) in chars.items():
            vis = cid in active_ids
            root.hide_render = not vis
            root.hide_viewport = not vis
            root.keyframe_insert("hide_render", frame=f0)
            root.keyframe_insert("hide_viewport", frame=f0)

        for c in sc.get("characters", []):
            cid = c["id"]
            if cid not in chars:
                continue
            root, arm_l, arm_r = chars[cid]
            p0 = c.get("pos", [0.0, 0.0])
            p1 = c.get("endPos", p0)
            # Map storyboard [x, y] -> Blender (X, Y depth, Z up)
            x0, y0 = p0[0] * 1.4, p0[1] * 1.5
            x1, y1 = p1[0] * 1.4, p1[1] * 1.5

            root.location = (x0, y0, 0.0)
            root.keyframe_insert("location", frame=f0)
            root.location = (x1, y1, 0.0)
            root.keyframe_insert("location", frame=f1)

            # Subtle walk/talk bounce keyframes every 8 frames
            is_moving = (p1 != p0)
            is_talking = bool(c.get("talking", False))
            pose = c.get("pose", "idle")
            for f in range(f0, f1 + 1, 8):
                t = (f - f0) / max(1, (f1 - f0))
                bx = x0 + (x1 - x0) * t
                by = y0 + (y1 - y0) * t
                bob = 0.06 * abs(math.sin((f - f0) * 0.35)) if (is_moving or is_talking) else 0.0
                root.location = (bx, by, bob)
                root.keyframe_insert("location", frame=f)

                # Arm gesture animation
                if pose in ("panic", "celebrate"):
                    arm_l.rotation_euler = (0, 2.3 + 0.25 * math.sin(f * 0.5), 0)
                    arm_r.rotation_euler = (0, -2.3 - 0.25 * math.sin(f * 0.5), 0)
                elif pose in ("wave", "point"):
                    arm_l.rotation_euler = (0, 0.22, 0)
                    arm_r.rotation_euler = (-0.5, -1.7 + 0.3 * math.sin(f * 0.4), 0)
                elif is_talking:
                    arm_l.rotation_euler = (-0.3 * abs(math.sin(f * 0.35)), 0.35, 0)
                    arm_r.rotation_euler = (-0.3 * abs(math.cos(f * 0.35)), -0.35, 0)
                else:
                    arm_l.rotation_euler = (0, 0.22, 0)
                    arm_r.rotation_euler = (0, -0.22, 0)
                arm_l.keyframe_insert("rotation_euler", frame=f)
                arm_r.keyframe_insert("rotation_euler", frame=f)


def build_and_render(project_dir: str, preview_frame=None, save_blend: bool = True):
    if bpy is None:
        raise RuntimeError("This script must be executed inside Blender (blender -b --python ... or Blender MCP).")

    pdir = Path(project_dir).resolve()
    storyboard = json.loads((pdir / "storyboard.json").read_text(encoding="utf-8"))
    timings = json.loads((pdir / "timings.json").read_text(encoding="utf-8"))

    cache_dir = pdir / "cache"
    cache_dir.mkdir(parents=True, exist_ok=True)

    fps = int(timings.get("fps", storyboard.get("fps", 30)))
    total_frames = int(timings.get("totalFrames", round(timings.get("durationSec", 60.0) * fps)))
    aspect = storyboard.get("aspect", "9:16")

    clear_scene()
    out_file = str(cache_dir / ("blender_preview.png" if preview_frame is not None else "blender_raw.mp4"))
    setup_render(aspect, fps, total_frames, out_file, preview_frame=preview_frame)

    build_cambodia_village()
    chars = {c["id"]: build_character(c) for c in storyboard.get("cast", [])}
    setup_world_and_lights(storyboard.get("scenes", []), fps)
    setup_camera_and_animation(storyboard, timings, chars)

    if save_blend:
        bpy.ops.wm.save_as_mainfile(filepath=str(cache_dir / "scene.blend"))

    if preview_frame is not None:
        bpy.context.scene.frame_set(int(preview_frame))
        bpy.ops.render.render(write_still=True)
    else:
        bpy.ops.render.render(animation=True)
    print(f"BLENDER_RENDER_OK: {out_file}")
    return out_file


def _parse_cli_args():
    argv = sys.argv
    if "--" in argv:
        argv = argv[argv.index("--") + 1 :]
    else:
        return None, None
    project = None
    preview = None
    i = 0
    while i < len(argv):
        if argv[i] == "--project" and i + 1 < len(argv):
            project = argv[i + 1]
            i += 2
        elif argv[i] == "--preview-frame" and i + 1 < len(argv):
            preview = int(argv[i + 1])
            i += 2
        else:
            i += 1
    return project, preview


if __name__ == "__main__" and bpy is not None:
    proj, prev = _parse_cli_args()
    if proj:
        build_and_render(proj, preview_frame=prev)
