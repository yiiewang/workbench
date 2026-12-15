#!/usr/bin/env python3
"""生成桌面宠物 M1 占位 3D 模型 GLB（程序化几何，无外部依赖）。

输出：frontend/src/assets/pet/pet.glb
用法：python3 frontend/scripts/gen-pet-glb.py
说明：节点命名约定（Three.js 侧按名取节点做动画；换真实猫模型时可选保留同名节点）：
  PetRoot / Body / ChestLight / Head / ArmL / ArmR / FootL / FootR
  Head 子节点：HeadMesh / Visor / CheekL / CheekR / EyeL / EyeR / HiL / HiR
              EarL / EarR / Antenna / Tip / MouthSmile / MouthWorried / MouthSleep
"""
import json
import math
import os
import struct

OUT = os.path.join(os.path.dirname(__file__), '..', 'src', 'assets', 'pet', 'pet.glb')


def sphere(rx, ry, rz, lat=14, lon=20):
    p, n, idx = [], [], []
    for y in range(lat + 1):
        th = y / lat * math.pi
        st, ct = math.sin(th), math.cos(th)
        for x in range(lon + 1):
            ph = x / lon * math.pi * 2
            cp, sp = math.cos(ph), math.sin(ph)
            ux, uy, uz = st * cp, ct, st * sp
            p.append((ux * rx, uy * ry, uz * rz))
            a, b, c = ux / rx, uy / ry, uz / rz
            l = math.sqrt(a * a + b * b + c * c) or 1
            n.append((a / l, b / l, c / l))
    for y in range(lat):
        for x in range(lon):
            a = y * (lon + 1) + x
            b = a + lon + 1
            idx += [a, b, a + 1, b, b + 1, a + 1]
    return p, n, idx


def cylinder(r_top, r_bot, h, seg=14):
    p, n, idx = [], [], []
    for y in range(2):
        rr = r_bot if y == 0 else r_top
        for x in range(seg + 1):
            a = x / seg * math.pi * 2
            c, s = math.cos(a), math.sin(a)
            p.append((c * rr, y * h, s * rr))
            n.append((c, 0, s))
    for x in range(seg):
        a = x
        b = a + seg + 1
        idx += [a, a + 1, b, b, a + 1, b + 1]
    for top in (0, 1):
        rr = r_top if top else r_bot
        yy = h if top else 0
        base = len(p)
        p.append((0, yy, 0))
        n.append((0, 1 if top else -1, 0))
        for x in range(seg + 1):
            a = x / seg * math.pi * 2
            p.append((math.cos(a) * rr, yy, math.sin(a) * rr))
            n.append((0, 1 if top else -1, 0))
        for x in range(seg):
            idx += [base, base + 1 + x, base + 2 + x]
    return p, n, idx


def cone(r, h, seg=14):
    p, n, idx = [], [], []
    nl = math.hypot(h, r) or 1
    for y in range(2):
        rr = r if y == 0 else 0.02
        yy = y * h
        for x in range(seg + 1):
            a = x / seg * math.pi * 2
            c, s = math.cos(a), math.sin(a)
            p.append((c * rr, yy, s * rr))
            n.append((c * h / nl, r / nl, s * h / nl))
    for x in range(seg):
        a = x
        b = a + seg + 1
        idx += [a, a + 1, b, b, a + 1, b + 1]
    base = len(p)
    p.append((0, 0, 0))
    n.append((0, -1, 0))
    for x in range(seg + 1):
        a = x / seg * math.pi * 2
        p.append((math.cos(a) * r, 0, math.sin(a) * r))
        n.append((0, -1, 0))
    for x in range(seg):
        idx += [base, base + 2 + x, base + 1 + x]
    return p, n, idx


def translate(geo, dx, dy, dz):
    p, n, idx = geo
    return [(x + dx, y + dy, z + dz) for x, y, z in p], n, idx


def combine(geos):
    p, n, idx = [], [], []
    for gp, gn, gi in geos:
        base = len(p)
        p += gp
        n += gn
        idx += [i + base for i in gi]
    return p, n, idx


def hex_rgb(h):
    h = h.lstrip('#')
    return [int(h[i:i + 2], 16) / 255 for i in (0, 2, 4)]


class GLB:
    def __init__(self):
        self.bin = bytearray()
        self.accessors = []
        self.buffer_views = []
        self.meshes = []
        self.nodes = []
        self.materials = []
        self.mat_cache = {}

    def _pad(self):
        while len(self.bin) % 4:
            self.bin.append(0)

    def add_accessor(self, data, comp_type, type_str, target, with_minmax=False):
        self._pad()
        offset = len(self.bin)
        if comp_type == 5126:
            fmt = '<' + 'f' * len(data)
            raw = struct.pack(fmt, *data)
        elif comp_type == 5123:
            fmt = '<' + 'H' * len(data)
            raw = struct.pack(fmt, *data)
        else:
            raise ValueError(comp_type)
        self.bin += raw
        bv = {'buffer': 0, 'byteOffset': offset, 'byteLength': len(raw), 'target': target}
        self.buffer_views.append(bv)
        count = len(data) // {'VEC3': 3, 'SCALAR': 1}[type_str]
        acc = {
            'bufferView': len(self.buffer_views) - 1,
            'componentType': comp_type,
            'count': count,
            'type': type_str,
        }
        if with_minmax:
            # min/max 只对 POSITION 有意义
            ncomp = 3
            acc['min'] = [min(data[i::ncomp]) for i in range(ncomp)]
            acc['max'] = [max(data[i::ncomp]) for i in range(ncomp)]
        self.accessors.append(acc)
        return len(self.accessors) - 1

    def material(self, name, color, emissive=None, rough=0.62):
        key = (color, emissive, rough)
        if key in self.mat_cache:
            return self.mat_cache[key]
        rgb = hex_rgb(color)
        m = {
            'name': name,
            'pbrMetallicRoughness': {
                'baseColorFactor': [rgb[0], rgb[1], rgb[2], 1.0],
                'metallicFactor': 0.05,
                'roughnessFactor': rough,
            },
            'doubleSided': False,
        }
        if emissive:
            er = hex_rgb(emissive)
            m['emissiveFactor'] = [er[0], er[1], er[2]]
        self.materials.append(m)
        self.mat_cache[key] = len(self.materials) - 1
        return len(self.materials) - 1

    def mesh(self, name, geo, mat_index):
        p, n, idx = geo
        pos_acc = self.add_accessor([c for pt in p for c in pt], 5126, 'VEC3', 34962, with_minmax=True)
        nrm_acc = self.add_accessor([c for nv in n for c in nv], 5126, 'VEC3', 34962)
        idx_acc = self.add_accessor(idx, 5123, 'SCALAR', 34963)
        self.meshes.append({
            'name': name,
            'primitives': [{
                'attributes': {'POSITION': pos_acc, 'NORMAL': nrm_acc},
                'indices': idx_acc,
                'material': mat_index,
            }],
        })
        return len(self.meshes) - 1

    def node(self, name, mesh_name=None, geo=None, mat_index=None, translation=None,
             rotation=None, children=None):
        node = {'name': name}
        if geo is not None:
            node['mesh'] = self.mesh(name, geo, mat_index)
        elif mesh_name:
            node['mesh'] = mesh_name
        if translation:
            node['translation'] = list(translation)
        if rotation:
            node['rotation'] = list(rotation)
        if children:
            node['children'] = list(children)
        self.nodes.append(node)
        return len(self.nodes) - 1

    def write(self, path, root_index):
        gltf = {
            'asset': {'version': '2.0', 'generator': 'workbench-gen-pet-glb'},
            'scene': 0,
            'scenes': [{'name': 'PetScene', 'nodes': [root_index]}],
            'nodes': self.nodes,
            'meshes': self.meshes,
            'materials': self.materials,
            'accessors': self.accessors,
            'bufferViews': self.buffer_views,
            'buffers': [{'byteLength': len(self.bin)}],
        }
        json_bytes = json.dumps(gltf, separators=(',', ':')).encode('utf-8')
        while len(json_bytes) % 4:
            json_bytes += b' '
        self._pad()
        bin_bytes = bytes(self.bin)
        total = 12 + 8 + len(json_bytes) + 8 + len(bin_bytes)
        with open(path, 'wb') as f:
            f.write(struct.pack('<4sII', b'glTF', 2, total))
            f.write(struct.pack('<I4s', len(json_bytes), b'JSON'))
            f.write(json_bytes)
            f.write(struct.pack('<I4s', len(bin_bytes), b'BIN\0'))
            f.write(bin_bytes)


def rot_z(theta):
    return [0.0, 0.0, math.sin(theta / 2), math.cos(theta / 2)]


def main():
    g = GLB()

    # 材质
    m_body = g.material('Body', '#c5e8da')
    m_head = g.material('Head', '#d8f1e7')
    m_arm = g.material('Arm', '#b6dfd1')
    m_foot = g.material('Foot', '#78b3a0')
    m_visor = g.material('Visor', '#14332d', rough=0.45)
    m_eye = g.material('Eye', '#e2fff3', emissive='#e2fff3')
    m_hi = g.material('EyeHi', '#ffffff', emissive='#ffffff')
    m_cheek = g.material('Cheek', '#f4a9a3', emissive='#f4a9a3', rough=0.8)
    m_mouth = g.material('Mouth', '#b9efd4', emissive='#b9efd4')
    m_lime = g.material('LimeGlow', '#cdf29b', emissive='#cdf29b')

    # 几何体（尺寸烤进顶点；节点仅做旋转/平移，方便 Three 动画）
    geo_body = sphere(0.78, 0.70, 0.62, 16, 22)
    geo_head = sphere(0.88, 0.72, 0.70, 16, 22)
    geo_visor = sphere(0.62, 0.42, 0.22, 14, 20)
    geo_eye = sphere(0.115, 0.15, 0.055, 10, 14)
    geo_hi = sphere(0.038, 0.038, 0.03, 8, 10)
    geo_cheek = sphere(0.105, 0.072, 0.032, 8, 12)
    geo_ear = cone(0.27, 0.44, 14)
    geo_antenna = cylinder(0.04, 0.052, 0.32, 10)
    geo_tip = sphere(0.115, 0.115, 0.115, 10, 14)
    geo_arm_l = translate(sphere(0.18, 0.36, 0.20, 12, 16), -0.18, -0.18, 0.02)
    geo_arm_r = translate(sphere(0.18, 0.36, 0.20, 12, 16), 0.18, -0.18, 0.02)
    geo_foot = sphere(0.27, 0.16, 0.34, 12, 16)
    geo_light = sphere(0.095, 0.095, 0.07, 10, 12)
    geo_mouth_dot = sphere(0.048, 0.034, 0.026, 8, 10)

    def mouth_geo(offsets):
        return combine([translate(geo_mouth_dot, dx, dy, 0) for dx, dy in offsets])

    geo_mouth_smile = mouth_geo([(-0.11, 0.025), (0, -0.01), (0.11, 0.025)])
    geo_mouth_worried = mouth_geo([(-0.11, -0.025), (0, 0.01), (0.11, -0.025)])
    geo_mouth_sleep = mouth_geo([(-0.11, 0), (0, 0), (0.11, 0)])

    # ---- 节点：先建子节点，再建父节点（索引无需有序） ----
    # Head 子节点（坐标相对 Head 枢轴，枢轴位于 (0, 0.64, 0)）
    head_children = []
    head_children.append(g.node('HeadMesh', geo=geo_head, mat_index=m_head, translation=(0, 0.31, 0.02)))
    head_children.append(g.node('Visor', geo=geo_visor, mat_index=m_visor, translation=(0, 0.29, 0.53)))
    head_children.append(g.node('CheekL', geo=geo_cheek, mat_index=m_cheek, translation=(-0.48, 0.16, 0.6)))
    head_children.append(g.node('CheekR', geo=geo_cheek, mat_index=m_cheek, translation=(0.48, 0.16, 0.6)))
    head_children.append(g.node('EyeL', geo=geo_eye, mat_index=m_eye, translation=(-0.23, 0.34, 0.775)))
    head_children.append(g.node('EyeR', geo=geo_eye, mat_index=m_eye, translation=(0.23, 0.34, 0.775)))
    head_children.append(g.node('HiL', geo=geo_hi, mat_index=m_hi, translation=(-0.205, 0.38, 0.825)))
    head_children.append(g.node('HiR', geo=geo_hi, mat_index=m_hi, translation=(0.205, 0.38, 0.825)))
    head_children.append(g.node('EarL', geo=geo_ear, mat_index=m_body, translation=(-0.5, 0.76, 0.02), rotation=rot_z(0.27)))
    head_children.append(g.node('EarR', geo=geo_ear, mat_index=m_body, translation=(0.5, 0.76, 0.02), rotation=rot_z(-0.27)))
    head_children.append(g.node('Antenna', geo=geo_antenna, mat_index=m_arm, translation=(0, 0.91, 0)))
    head_children.append(g.node('Tip', geo=geo_tip, mat_index=m_lime, translation=(0, 1.26, 0)))
    head_children.append(g.node('MouthSmile', geo=geo_mouth_smile, mat_index=m_mouth, translation=(0, 0.165, 0.758)))
    head_children.append(g.node('MouthWorried', geo=geo_mouth_worried, mat_index=m_mouth, translation=(0, 0.165, 0.758)))
    head_children.append(g.node('MouthSleep', geo=geo_mouth_sleep, mat_index=m_mouth, translation=(0, 0.165, 0.758)))
    head_index = g.node('Head', translation=(0, 0.64, 0), children=head_children)

    body_index = g.node('Body', geo=geo_body, mat_index=m_body, translation=(0, -0.05, 0))
    light_index = g.node('ChestLight', geo=geo_light, mat_index=m_lime, translation=(0, -0.2, 0.605))
    arm_l_index = g.node('ArmL', geo=geo_arm_l, mat_index=m_arm, translation=(-0.66, 0.16, 0))
    arm_r_index = g.node('ArmR', geo=geo_arm_r, mat_index=m_arm, translation=(0.66, 0.16, 0))
    foot_l_index = g.node('FootL', geo=geo_foot, mat_index=m_foot, translation=(-0.36, -0.62, 0.12))
    foot_r_index = g.node('FootR', geo=geo_foot, mat_index=m_foot, translation=(0.36, -0.62, 0.12))
    root_index = g.node('PetRoot', children=[
        body_index, light_index, head_index, arm_l_index, arm_r_index, foot_l_index, foot_r_index
    ])

    os.makedirs(os.path.dirname(OUT), exist_ok=True)
    g.write(OUT, root_index)
    print('wrote', os.path.normpath(OUT), len(g.bin), 'bytes bin')


if __name__ == '__main__':
    main()
