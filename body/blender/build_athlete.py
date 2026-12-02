# Build a photographic athlete with MPFB and save body/blender/athlete.blend.
# Run: Blender --background --python body/blender/build_athlete.py
import importlib
import os
import sys

import bpy

# Point MPFB_ASSET_PACKS at a folder with the downloaded MakeHuman zip packs.
PACKS = os.environ.get("MPFB_ASSET_PACKS", os.path.join(os.path.dirname(__file__), "mhpacks"))
OUT = os.path.join(os.path.dirname(__file__), "athlete.blend")


def dynamic_import(absolute_package_str, key):
    for amod in sys.modules:
        if amod.endswith(absolute_package_str):
            mod = importlib.import_module(amod)
            if hasattr(mod, key):
                return getattr(mod, key)
    raise ValueError(absolute_package_str + " " + key)


def main():
    HumanService = dynamic_import("mpfb.services.humanservice", "HumanService")
    AssetService = dynamic_import("mpfb.services.assetservice", "AssetService")
    LocationService = dynamic_import("mpfb.services.locationservice", "LocationService")
    HumanObjectProperties = dynamic_import("mpfb.entities.objectproperties", "HumanObjectProperties")
    TargetService = dynamic_import("mpfb.services.targetservice", "TargetService")

    user = LocationService.get_user_data()
    print("asset root", user, flush=True)
    skin_probe = os.path.join(user, "skins")
    if not os.path.isdir(skin_probe):
        for fn in ("system.zip", "skins02.zip", "shirts01.zip", "pants03.zip", "brows.zip", "lashes.zip"):
            path = os.path.join(PACKS, fn)
            if not os.path.exists(path) or os.path.getsize(path) < 1000:
                print("missing", fn, flush=True)
                continue
            err = AssetService.fix_and_extract_asset_pack_zip(path, user)
            print("pack", fn, err, flush=True)

    if hasattr(AssetService, "rescan_pack_metadata"):
        AssetService.rescan_pack_metadata()

    bpy.ops.wm.read_factory_settings(use_empty=True)
    human = HumanService.create_human()

    # Athletic young man. gender 1 is male in MakeHuman.
    for key, val in (
        ("gender", 1.0),
        ("age", 0.58),
        ("muscle", 0.92),
        ("weight", 0.46),
        ("height", 0.72),
        ("caucasian", 0.72),
        ("african", 0.18),
        ("asian", 0.10),
    ):
        try:
            HumanObjectProperties.set_value(key, val, entity_reference=human)
        except Exception as exc:
            print("skip macro", key, exc, flush=True)
    TargetService.reapply_macro_details(human)

    rig = HumanService.add_builtin_rig(human, "game_engine")
    print("rig", rig.name if rig else None, flush=True)

    skin = AssetService.find_asset_absolute_path(
        "toigo_light_skin_male_bronze.mhmat", asset_subdir="skins"
    )
    if skin is None:
        skin = AssetService.find_asset_absolute_path(
            "young_caucasian_male.mhmat", asset_subdir="skins"
        )
    if skin is None:
        # any male skin
        roots = []
        if hasattr(AssetService, "get_asset_roots"):
            roots = AssetService.get_asset_roots()
        print("no preferred skin, roots", roots, flush=True)
        raise SystemExit("skin not found")
    print("skin", skin, flush=True)
    HumanService.set_character_skin(skin, human, skin_type="ENHANCED_SSS")

    def add(subdir, fname, atype):
        path = AssetService.find_asset_absolute_path(fname, asset_subdir=subdir)
        print("asset", atype, fname, "->", path, flush=True)
        if path:
            HumanService.add_mhclo_asset(path, human, asset_type=atype, material_type="MAKESKIN")

    if not AssetService.find_asset_absolute_path("high-poly.mhclo", asset_subdir="eyes"):
        add("eyes", "low-poly.mhclo", "Eyes")
    else:
        add("eyes", "high-poly.mhclo", "Eyes")
    add("eyebrows", "mindfront_eyebrows_04.mhclo", "Eyebrows")
    add("eyelashes", "eyelashes01.mhclo", "Eyelashes")
    add("teeth", "teeth_base.mhclo", "Teeth")
    add("clothes", "namuhekam_male_polo_shirt.mhclo", "Clothes")
    add("clothes", "elvs_male_trouser_short_1.mhclo", "Clothes")

    # short hair if the system pack has one
    hair_names = [
        "short02.mhclo",
        "short04.mhclo",
        "short01.mhclo",
        "short03.mhclo",
    ]
    for name in hair_names:
        path = AssetService.find_asset_absolute_path(name, asset_subdir="hair")
        if path:
            add("hair", name, "Hair")
            break
    else:
        print("no short hair in the first names; listing later", flush=True)

    # Hide helper widgets.
    for ob in bpy.data.objects:
        n = ob.name.lower()
        if "helper" in n or "joint" in n or "cube" in n:
            ob.hide_render = True
            ob.hide_viewport = True

    arm = None
    for ob in bpy.data.objects:
        if ob.type == "ARMATURE":
            arm = ob
            break
    if arm:
        print("BONES", sorted(b.name for b in arm.data.bones), flush=True)

    bpy.ops.file.pack_all()
    bpy.ops.wm.save_as_mainfile(filepath=OUT)
    print("saved", OUT, flush=True)


if __name__ == "__main__":
    main()
