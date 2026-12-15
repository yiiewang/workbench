// 桌面宠物 3D 引擎（M1）：Three.js 透明渲染 + GLB 模型 + 节点动画。
// Three.js 按需动态加载（首次启用宠物时才拉取 chunk）；无 WebGL / 加载失败由调用方降级。
// GLB 节点命名约定见 frontend/scripts/gen-pet-glb.py；替换模型时同名节点会被自动动画，
// 缺失节点则退化为整模晃动/转向，仍可正常显示。
import type * as THREE_NS from 'three'

export interface PetRenderer {
  ok: boolean
  render(state: string, t: number, facing: number, mood: string): void
  dispose(): void
}

const CANVAS_SIZE = 148

export async function createPetEngine(canvas: HTMLCanvasElement, glbUrl: string): Promise<PetRenderer> {
  const THREE = await import('three')
  const { GLTFLoader } = await import('three/examples/jsm/loaders/GLTFLoader.js')

  const renderer = new THREE.WebGLRenderer({ canvas, alpha: true, antialias: true, premultipliedAlpha: false })
  renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, 2))
  renderer.setSize(CANVAS_SIZE, CANVAS_SIZE, false)
  renderer.outputColorSpace = THREE.SRGBColorSpace
  renderer.setClearColor(0x000000, 0)

  const scene = new THREE.Scene()
  const camera = new THREE.PerspectiveCamera(30, 1, 0.1, 30)
  camera.position.set(0, 0.5, 5.85)
  camera.lookAt(0, 0.52, 0)

  const hemi = new THREE.HemisphereLight(0xffffff, 0x8fa39a, 1.45)
  scene.add(hemi)
  const key = new THREE.DirectionalLight(0xffffff, 1.15)
  key.position.set(1.6, 3.2, 2.6)
  scene.add(key)
  const fill = new THREE.DirectionalLight(0xdff5ea, 0.45)
  fill.position.set(-2.2, 1.2, 1.8)
  scene.add(fill)

  let gltf: { scene: THREE_NS.Group }
  try {
    gltf = await new GLTFLoader().loadAsync(glbUrl) as unknown as { scene: THREE_NS.Group }
  } catch (e) {
    renderer.dispose()
    throw e
  }

  const wrap = new THREE.Group()
  wrap.add(gltf.scene)
  scene.add(wrap)

  const found = new Map<string, THREE_NS.Object3D>()
  gltf.scene.traverse((o) => {
    if (o.name) found.set(o.name, o)
    const mesh = o as THREE_NS.Mesh
    if (mesh.isMesh) mesh.frustumCulled = false
  })
  const node = (name: string): THREE_NS.Object3D | null => found.get(name) || null

  const origin = new Map<THREE_NS.Object3D, { x: number; y: number; z: number }>()
  for (const name of ['Head', 'ArmL', 'ArmR', 'FootL', 'FootR']) {
    const n = node(name)
    if (n) origin.set(n, { x: n.position.x, y: n.position.y, z: n.position.z })
  }

  const glowNodes = ['Tip', 'ChestLight'].map((n) => node(n)).filter(Boolean) as THREE_NS.Object3D[]
  const glowMats: THREE_NS.MeshStandardMaterial[] = []
  for (const g of glowNodes) {
    g.traverse((o) => {
      const m = (o as THREE_NS.Mesh).material as THREE_NS.MeshStandardMaterial | undefined
      if (m && m.emissive) glowMats.push(m)
    })
  }

  const setVisible = (name: string, visible: boolean) => {
    const n = node(name)
    if (n) n.visible = visible
  }

  let disposed = false

  function render(state: string, t: number, facing: number, mood: string) {
    if (disposed) return

    const sleeping = state === 'sleep'
    const blinkPhase = t % 4.4
    const blink = blinkPhase < 0.13 ? Math.sin(blinkPhase / 0.13 * Math.PI) : 0
    const eyeSy = sleeping ? 0.12 : Math.max(0.12, 1 - blink * 0.88)

    const moving = state === 'walk' || state === 'run'
    const freq = state === 'run' ? 14 : 9
    const bob = moving
      ? (state === 'run' ? 0.055 : 0.032) * Math.abs(Math.sin(t * freq))
      : sleeping ? 0.018 * Math.sin(t * 1.1)
      : state === 'drag' ? 0.02 * Math.sin(t * 7)
      : 0.03 * Math.sin(t * 2.2)
    const roll = moving
      ? (state === 'run' ? 0.13 : 0.085) * Math.sin(t * freq)
      : sleeping ? -0.14
      : state === 'drag' ? 0.12 * Math.sin(t * 7)
      : state === 'thrown' ? 0.18 * Math.sin(t * 15)
      : 0.02 * Math.sin(t * 1.2)

    let yaw = (facing < 0 ? -1 : 1) * 0.52 + 0.05 * Math.sin(t * 0.9)
    if (sleeping) yaw = (facing < 0 ? -1 : 1) * 0.34

    wrap.position.set(0, 0.08 + bob, 0)
    wrap.rotation.set(0, yaw, roll)

    const head = node('Head')
    if (head) {
      const tilt = 0.05 * Math.sin(t * 1.3)
        + (state === 'think' ? -0.16 : 0)
        + (sleeping ? -0.12 : 0)
        + (state === 'touch' ? 0.1 : 0)
      const nod = (state === 'think' ? 0.06 * Math.sin(t * 1.9) : 0)
        + (sleeping ? 0.26 : 0)
        + (state === 'touch' ? -0.12 : 0)
      head.rotation.set(nod, 0, tilt)
    }

    const armSwing = moving ? (state === 'run' ? 0.62 : 0.42) * Math.sin(t * freq) : 0.06 * Math.sin(t * 1.4)
    let aL = armSwing
    let aR = -armSwing
    if (state === 'drag' || state === 'jump' || state === 'thrown') {
      const up = state === 'drag' ? 1.55 : 1.25
      aL = -up
      aR = up
    }
    const armL = node('ArmL')
    const armR = node('ArmR')
    if (armL) armL.rotation.set(0, 0, aL)
    if (armR) armR.rotation.set(0, 0, aR)

    const stepL = moving ? 0.13 * Math.max(0, Math.sin(t * freq)) : 0
    const stepR = moving ? 0.13 * Math.max(0, -Math.sin(t * freq)) : 0
    const stepZL = moving ? 0.09 * Math.sin(t * freq) : 0
    const stepZR = moving ? -0.09 * Math.sin(t * freq) : 0
    const footL = node('FootL')
    const footR = node('FootR')
    if (footL && origin.has(footL)) {
      const o = origin.get(footL)!
      footL.position.set(o.x, o.y + stepL, o.z + stepZL)
    }
    if (footR && origin.has(footR)) {
      const o = origin.get(footR)!
      footR.position.set(o.x, o.y + stepR, o.z + stepZR)
    }

    for (const name of ['EyeL', 'EyeR']) {
      const eye = node(name)
      if (eye) eye.scale.set(1, eyeSy, 1)
    }
    const showHi = blink < 0.5 && !sleeping
    setVisible('HiL', showHi)
    setVisible('HiR', showHi)

    const mouthSleep = sleeping || mood === 'sleepy'
    const mouthWorried = !mouthSleep && mood === 'worried'
    setVisible('MouthSleep', mouthSleep)
    setVisible('MouthWorried', mouthWorried)
    setVisible('MouthSmile', !mouthSleep && !mouthWorried)

    const thinking = state === 'think'
    const glow = thinking ? 0.85 + 0.35 * Math.abs(Math.sin(t * 3.2)) : 0.75
    for (const m of glowMats) m.emissiveIntensity = glow

    renderer.render(scene, camera)
  }

  function dispose() {
    if (disposed) return
    disposed = true
    scene.traverse((o) => {
      const mesh = o as THREE_NS.Mesh
      if (mesh.isMesh) {
        mesh.geometry?.dispose()
        const mats = Array.isArray(mesh.material) ? mesh.material : [mesh.material]
        for (const m of mats) m?.dispose?.()
      }
    })
    renderer.dispose()
  }

  return { ok: true, render, dispose }
}
