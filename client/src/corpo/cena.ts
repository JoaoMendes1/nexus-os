import * as THREE from 'three'
import { RoomEnvironment } from 'three/examples/jsm/environments/RoomEnvironment.js'
import { SITIOS, type Sitio } from './medidas'
import { interpolar, type Mistura, type Modelo } from './modelo'
import enderecoRelevo from './modelo/relevo.webp'

// A cena 3D da tela Corpo: o boneco, as fitas métricas em volta dele, a luz e a câmera. Não
// sabe de React: a tela manda o que mostrar e recebe, a cada quadro, onde cada fita está.

// Onde uma fita aparece na tela, em pixels: a ponta esquerda e a direita dela.
export type Ancora = { esqX: number; esqY: number; dirX: number; dirY: number }
export type EstiloCorpo = 'humano' | 'atleta' | 'holograma'
export type AnguloCorpo = 'frente' | 'lado' | 'costas'

const PONTOS_FITA = 96
const FOLGA = 0.35 // cm entre a pele e a fita
const LARGURA_FITA = 0.7
const LARGURA_ESCOLHIDA = 2.4

type Fita = {
  malha: THREE.Mesh<THREE.BufferGeometry, THREE.ShaderMaterial>
  pontos: Float32Array // pontos crus do anel
  curva: Float32Array // PONTOS_FITA pontos igualmente espaçados
  foco: number // 0 = fina, 1 = escolhida
  volta: number // quanto da volta já foi dada, 0 a 1
}

// Desenho do corpo no shader: pele natural, rosto humano (sobrancelhas e lábios sutis),
// olhos (esclera, íris e pupila), cabelo curto, bermuda esportiva e tênis.
const DESENHO = `
vec3 tinta = vec3(0.0);
float visor = 0.0;
float friso = 0.0;
vec2 inclina = vec2(0.0); // quanto o relevo sobe de um pixel para o vizinho, em cm
// Média de cinco pontos: a imagem só tem 256 alturas, e os degraus apareceriam de perto.
float altura(vec2 p) {
  vec2 d = 1.5 / vec2(textureSize(uRelevo, 0));
  return 0.2 * (texture2D(uRelevo, p).r + texture2D(uRelevo, p + d).r + texture2D(uRelevo, p - d).r + texture2D(uRelevo, p + vec2(d.x, -d.y)).r + texture2D(uRelevo, p + vec2(-d.x, d.y)).r);
}
void pintar(float de, float ate) {
  if (vParte > 4.5) {
    // Cabelo curto esculpido, com leve variação de tom.
    float fios = 0.94 + 0.06 * sin(vMapa.x * 160.0 + sin(vMapa.y * 50.0));
    tinta = uCabelo * fios;
    return;
  }
  if (vParte > 3.5) {
    // Olhos: esclera clara, íris castanha escura e pupila com brilho úmido.
    float r = length(vMapa);
    float aa = fwidth(r) + 0.02;
    float iris = 1.0 - smoothstep(0.36 - aa, 0.36 + aa, r);
    float pupila = 1.0 - smoothstep(0.17 - aa, 0.17 + aa, r);
    float anel = smoothstep(0.24, 0.36, r) * iris;
    vec3 corOlho = mix(uOlhoBranco, mix(uIris, uIris * 0.55, anel), iris);
    tinta = mix(corOlho, uVisor * 0.25, pupila);
    visor = 1.0;
    return;
  }
  if (vParte > 2.5) {
    // Tênis esportivo com sola clara e acabamento limpo.
    float sola = 1.0 - smoothstep(1.5, 1.7, vAltura);
    friso = (1.0 - smoothstep(0.12, 0.3, abs(vAltura - 2.1))) * 0.2 * uComRoupa;
    tinta = mix(uBermuda, uSola, sola);
    return;
  }
  if (vParte > 1.5) {
    // Rosto humano real: pele limpa + sobrancelhas arqueadas suaves + tom sutil nos lábios.
    vec2 f = vMapa * 20.0;
    float ax = abs(f.x);
    float tSob = clamp((ax - 1.15) / 3.55, 0.0, 1.0);
    float ySob = 1.45 + 0.38 * sin(tSob * 2.75) - 0.12 * tSob;
    float esp = mix(0.42, 0.18, tSob);
    float sob = (1.0 - smoothstep(esp * 0.55, esp, abs(f.y - ySob))) * smoothstep(0.9, 1.35, ax) * (1.0 - smoothstep(4.35, 4.95, ax));
    float labio = (1.0 - smoothstep(0.45, 0.95, abs(f.y + 4.35))) * (1.0 - smoothstep(1.6, 2.55, ax));
    vec3 corRosto = mix(uPele, uLabio, labio * 0.26 * uComRoupa);
    tinta = mix(corRosto, uCabelo, sob * 0.72 * uComRoupa);
    return;
  }
  float h = altura(vMapa);
  float roupa = uComRoupa * step(0.5, vParte) * smoothstep(de - 0.14, de + 0.14, vAltura) * (1.0 - smoothstep(ate - 0.14, ate + 0.14, vAltura));
  float alto = uDefinicao * (1.0 - 0.65 * roupa);
  inclina = alto * vec2(altura(vMapa + dFdx(vMapa)) - h, altura(vMapa + dFdy(vMapa)) - h);
  float fundo = (1.0 - smoothstep(0.0, 0.44, h)) * min(uDefinicao * 0.52, 1.0);
  friso = uComRoupa * step(0.5, vParte) * (1.0 - smoothstep(0.18, 0.3, min(abs(vAltura - de), abs(vAltura - ate)))) * 0.15;
  tinta = mix(mix(uPele, uSulco, fundo * uSulcoForca), uBermuda, roupa);
}
// A normal inclina conforme a altura muda de um pixel para o outro.
vec3 comRelevo(vec3 pos, vec3 n, vec2 dh, float face) {
  vec3 dx = dFdx(pos), dy = dFdy(pos);
  vec3 r1 = cross(dy, n), r2 = cross(n, dx);
  float det = dot(dx, r1) * face;
  vec3 g = sign(det) * (dh.x * r1 + dh.y * r2);
  return normalize(abs(det) * n - g);
}`

const MOLA = (atual: number, alvo: number, dt: number, rapidez: number) => atual + (alvo - atual) * (1 - Math.exp(-rapidez * dt))
const suave = (t: number) => t * t * (3 - 2 * t)

export class CenaCorpo {
  private readonly renderizador: THREE.WebGLRenderer
  private readonly cena = new THREE.Scene()
  private readonly camera = new THREE.PerspectiveCamera(26, 1, 10, 2000)
  private readonly boneco = new THREE.Group()
  private readonly corpo: THREE.Mesh<THREE.BufferGeometry, THREE.MeshPhysicalMaterial>
  private readonly fitas = {} as Record<Sitio, Fita>
  private readonly chao: THREE.Mesh<THREE.PlaneGeometry, THREE.ShaderMaterial>
  private readonly luzes: { principal: THREE.DirectionalLight; contraOuro: THREE.DirectionalLight; contraBrasa: THREE.DirectionalLight; ceu: THREE.HemisphereLight }
  private readonly uniformes = {
    uRespiro: { value: 0 },
    uBalanco: { value: 0 },
    uRevela: { value: 0 },
    uPele: { value: new THREE.Color() },
    uCabelo: { value: new THREE.Color() },
    uOlhoBranco: { value: new THREE.Color() },
    uIris: { value: new THREE.Color() },
    uLabio: { value: new THREE.Color() },
    uSulco: { value: new THREE.Color() },
    uBermuda: { value: new THREE.Color() },
    uSola: { value: new THREE.Color() },
    uVisor: { value: new THREE.Color() },
    uBrilho: { value: new THREE.Color() },
    uRelevo: { value: new THREE.Texture() },
    uDefinicao: { value: 0 }, // cm de relevo dos músculos; zero até a imagem chegar
    uComRoupa: { value: 1 },
    uSulcoForca: { value: 0.32 },
  }

  private mistura: Mistura
  private origem: Mistura
  private destino: Mistura
  private transicao = 1

  private medidos = new Set<Sitio>()
  private escolhido: Sitio | null = null
  private destaqueAlvo: Float32Array
  private relogio = 0
  private anterior = 0
  private quadro = 0
  private visivel = true
  private giro = 0.35
  private giroMao: number | null = null // giro deixado pelo dedo; nulo = balança sozinho
  private inercia = 0
  private arrastando = false
  private soltoEm = -10
  private alvoCam = { y: 90, dist: 500, giro: 0 }
  private cam = { y: 90, dist: 620 }
  private margem = { lado: 0, topo: 0, base: 0 }
  private estilo: EstiloCorpo = 'humano'
  private corDisciplina = new THREE.Color()
  private fantasma: THREE.Mesh<THREE.BufferGeometry, THREE.MeshBasicMaterial> | null = null
  private readonly limpar: (() => void)[] = []

  private readonly tela: HTMLCanvasElement
  private readonly modelo: Modelo
  private readonly aoDesenhar: (ancoras: Record<Sitio, Ancora>, revelado: number) => void
  private readonly parado: boolean

  constructor(tela: HTMLCanvasElement, modelo: Modelo, inicial: Mistura, aoDesenhar: (ancoras: Record<Sitio, Ancora>, revelado: number) => void, parado: boolean) {
    this.tela = tela
    this.modelo = modelo
    this.aoDesenhar = aoDesenhar
    this.parado = parado
    this.mistura = this.origem = this.destino = inicial

    this.renderizador = new THREE.WebGLRenderer({ canvas: tela, antialias: true, alpha: true, powerPreference: 'low-power' })
    this.renderizador.toneMapping = THREE.ACESFilmicToneMapping
    this.renderizador.shadowMap.enabled = true
    this.renderizador.shadowMap.type = THREE.PCFShadowMap

    const pmrem = new THREE.PMREMGenerator(this.renderizador)
    const sala = new RoomEnvironment()
    this.cena.environment = pmrem.fromScene(sala, 0.05).texture
    pmrem.dispose()
    sala.dispose()

    this.corpo = this.criarCorpo()
    this.destaqueAlvo = new Float32Array(modelo.n)
    this.boneco.add(this.corpo)
    for (const s of SITIOS) {
      this.fitas[s] = this.criarFita(s)
      this.boneco.add(this.fitas[s].malha)
    }
    this.chao = this.criarChao()
    this.boneco.add(this.chao)
    this.cena.add(this.boneco)

    this.luzes = {
      principal: new THREE.DirectionalLight(0xffffff, 1),
      contraOuro: new THREE.DirectionalLight(0xffffff, 1),
      contraBrasa: new THREE.DirectionalLight(0xffffff, 1),
      ceu: new THREE.HemisphereLight(0xffffff, 0xffffff, 1),
    }
    const { principal, contraOuro, contraBrasa } = this.luzes
    principal.position.set(-110, 260, 210)
    principal.target.position.set(0, 95, 0)
    principal.castShadow = true
    principal.shadow.mapSize.set(1024, 1024)
    principal.shadow.bias = -0.0006
    principal.shadow.normalBias = 1.6
    principal.shadow.radius = 5
    Object.assign(principal.shadow.camera, { left: -110, right: 110, top: 120, bottom: -120, near: 50, far: 700 })
    contraOuro.position.set(190, 150, -330)
    contraBrasa.position.set(-210, 90, -290)
    // Sem sombra, a luz de trás vazaria para os sulcos do peito e da axila.
    for (const luz of [contraOuro, contraBrasa]) {
      luz.target.position.set(0, 95, 0)
      luz.castShadow = true
      luz.shadow.mapSize.set(1024, 1024)
      luz.shadow.normalBias = 1.2
      Object.assign(luz.shadow.camera, { left: -110, right: 110, top: 120, bottom: -120, near: 50, far: 800 })
    }
    this.cena.add(...Object.values(this.luzes), principal.target, contraOuro.target, contraBrasa.target)

    this.aplicarForma()
    this.lerCores()
    this.ligarGestos()
    this.carregarRelevo()
    if (parado) {
      this.uniformes.uRevela.value = 1
      for (const s of SITIOS) this.fitas[s].volta = 1
    }
  }

  // ---------- montagem ----------

  private criarCorpo() {
    const { modelo } = this
    const g = new THREE.BufferGeometry()
    g.setAttribute('position', new THREE.BufferAttribute(new Float32Array(modelo.n * 3), 3).setUsage(THREE.DynamicDrawUsage))
    g.setAttribute('normal', new THREE.BufferAttribute(new Float32Array(modelo.n * 3), 3).setUsage(THREE.DynamicDrawUsage))
    g.setAttribute('aRespiro', new THREE.BufferAttribute(modelo.respiro, 3))
    g.setAttribute('aBalanco', new THREE.BufferAttribute(modelo.balanco, 3))
    g.setAttribute('aParte', new THREE.BufferAttribute(Float32Array.from(modelo.partes), 1))
    g.setAttribute('aMapa', new THREE.BufferAttribute(modelo.uv, 2))
    g.setAttribute('aDestaque', new THREE.BufferAttribute(new Float32Array(modelo.n), 1).setUsage(THREE.DynamicDrawUsage))
    g.setIndex(new THREE.BufferAttribute(modelo.faces, 1))
    g.boundingSphere = new THREE.Sphere(new THREE.Vector3(0, 90, 0), 200)

    const m = new THREE.MeshPhysicalMaterial({ roughness: 0.5, metalness: 0.35, clearcoat: 0.35, clearcoatRoughness: 0.4 })
    // Respirar e balançar somam na placa de vídeo: a malha não volta a ser enviada a cada quadro.
    m.onBeforeCompile = (sh) => {
      Object.assign(sh.uniforms, this.uniformes)
      const passados = 'varying float vParte;\nvarying vec2 vMapa;\nvarying float vDestaque;\nvarying float vAltura;'
      sh.vertexShader = sh.vertexShader
        .replace('#include <common>', `#include <common>\nattribute vec3 aRespiro;\nattribute vec3 aBalanco;\nattribute float aParte;\nattribute vec2 aMapa;\nattribute float aDestaque;\nuniform float uRespiro;\nuniform float uBalanco;\n${passados}`)
        .replace('#include <begin_vertex>', `vec3 transformed = position + aRespiro * uRespiro + aBalanco * uBalanco;\nvParte = aParte;\nvMapa = aMapa;\nvDestaque = aDestaque;\nvAltura = position.y;`)
      sh.fragmentShader = sh.fragmentShader
        .replace('#include <common>', `#include <common>\nuniform float uRevela;\nuniform vec3 uPele;\nuniform vec3 uCabelo;\nuniform vec3 uOlhoBranco;\nuniform vec3 uIris;\nuniform vec3 uLabio;\nuniform vec3 uSulco;\nuniform vec3 uBermuda;\nuniform vec3 uSola;\nuniform vec3 uVisor;\nuniform vec3 uBrilho;\nuniform sampler2D uRelevo;\nuniform float uDefinicao;\nuniform float uComRoupa;\nuniform float uSulcoForca;\n${passados}\n${DESENHO}`)
        .replace('#include <clipping_planes_fragment>', `#include <clipping_planes_fragment>\nif (vAltura > uRevela * ${(modelo.altura * 1.03).toFixed(2)}) discard;`)
        .replace('#include <color_fragment>', `#include <color_fragment>\npintar(${modelo.barra[0].toFixed(2)}, ${modelo.barra[1].toFixed(2)});\ndiffuseColor.rgb = mix(tinta, uBrilho, vDestaque * 0.45);`)
        .replace('#include <roughnessmap_fragment>', 'float roughnessFactor = mix(roughness, 0.12, visor);')
        .replace('#include <normal_fragment_maps>', 'normal = comRelevo(-vViewPosition, normal, inclina, faceDirection);')
        .replace(
          '#include <emissivemap_fragment>',
          // A borda da varredura acende; a parte escolhida ganha um brilho leve.
          `#include <emissivemap_fragment>\nfloat borda = (1.0 - smoothstep(0.0, 6.0, uRevela * ${(modelo.altura * 1.03).toFixed(2)} - vAltura)) * step(uRevela, 0.999);\ntotalEmissiveRadiance += uBrilho * (borda * 1.6 + vDestaque * 0.16 + friso * 0.9);`,
        )
    }
    const corpo = new THREE.Mesh(g, m)
    corpo.castShadow = corpo.receiveShadow = true
    corpo.frustumCulled = false
    return corpo
  }

  // Sem a imagem (rede caiu), o corpo fica liso, mas continua com as medidas certas.
  private carregarRelevo() {
    new THREE.TextureLoader().load(
      enderecoRelevo,
      (t) => {
        t.anisotropy = 4
        this.uniformes.uRelevo.value = t
        this.comRelevo = true
        this.limpar.push(() => t.dispose())
        this.definir()
        this.pedirQuadro()
      },
      undefined,
      (e) => console.error('relevo do corpo 3D', e),
    )
  }
  private comRelevo = false

  // Barriga pequena para a altura, músculo à mostra; barriga grande, corpo mais liso. Relevo
  // contido para parecer escultura iluminada, não blocos pintados.
  private definir() {
    const cintura = this.modelo.contorno('cintura', this.mistura) / this.modelo.altura
    const forca = Math.min(1.0, Math.max(0.15, 1.0 - (cintura - 0.44) * 5.0))
    const ganho = this.estilo === 'atleta' ? 1.25 : 0.92
    this.uniformes.uDefinicao.value = this.comRelevo ? this.modelo.relevoCm * ganho * forca : 0
  }

  private criarFita(s: Sitio): Fita {
    const g = new THREE.BufferGeometry()
    const n = PONTOS_FITA + 1
    g.setAttribute('position', new THREE.BufferAttribute(new Float32Array(n * 2 * 3), 3).setUsage(THREE.DynamicDrawUsage))
    g.setAttribute('uv', new THREE.BufferAttribute(new Float32Array(n * 2 * 2), 2).setUsage(THREE.DynamicDrawUsage))
    const idx: number[] = []
    for (let i = 0; i < PONTOS_FITA; i++) idx.push(i * 2, i * 2 + 1, i * 2 + 2, i * 2 + 1, i * 2 + 3, i * 2 + 2)
    g.setIndex(idx)
    const m = new THREE.ShaderMaterial({
      side: THREE.DoubleSide,
      transparent: true,
      uniforms: {
        uCor: { value: new THREE.Color() },
        uTraco: { value: new THREE.Color() },
        uFoco: { value: 0 },
        uVolta: { value: 0 },
        uApaga: { value: 1 },
        uTotal: { value: 1 },
      },
      vertexShader: `
        varying vec2 vUv;
        void main() {
          vUv = uv;
          vec4 vista = modelViewMatrix * vec4(position, 1.0);
          gl_Position = projectionMatrix * vista;
          // Só na disputa de profundidade, a fita fica 2 cm mais perto: a pele que se mexe
          // embaixo não a engole aos pedaços.
          vec4 perto = projectionMatrix * vec4(vista.xyz * (1.0 - 2.0 / length(vista.xyz)), 1.0);
          gl_Position.z = perto.z / perto.w * gl_Position.w;
        }`,
      // uv.x está em centímetros: cada traço da fita é um centímetro de verdade.
      fragmentShader: `
        uniform vec3 uCor; uniform vec3 uTraco; uniform float uFoco; uniform float uVolta; uniform float uApaga; uniform float uTotal;
        varying vec2 vUv;
        float traco(float x, float passo, float esp) {
          float d = abs(fract(x / passo + 0.5) - 0.5) * passo;
          float aa = fwidth(x);
          return (1.0 - smoothstep(esp, esp + aa, d)) * (1.0 - smoothstep(0.25, 0.6, aa / passo));
        }
        void main() {
          if (vUv.x > uVolta * uTotal) discard;
          float y = vUv.y;
          float cm = traco(vUv.x, 1.0, 0.05) * step(y, 0.34);
          float cinco = traco(vUv.x, 5.0, 0.08) * step(y, 0.52);
          float dez = traco(vUv.x, 10.0, 0.13) * step(y, 0.78);
          float t = max(max(cm, cinco), dez) * smoothstep(0.35, 0.9, uFoco);
          float luz = gl_FrontFacing ? 1.0 : 0.55;
          float borda = smoothstep(0.0, 0.06, y) * smoothstep(0.0, 0.06, 1.0 - y);
          gl_FragColor = vec4(mix(uCor, uTraco, t) * luz * mix(0.8, 1.0, borda), uApaga);
          #include <colorspace_fragment>
        }`,
    })
    const malha = new THREE.Mesh(g, m)
    malha.frustumCulled = false
    malha.visible = false
    malha.renderOrder = 1
    return { malha, pontos: new Float32Array(this.modelo.aneis[s].n * 3), curva: new Float32Array(PONTOS_FITA * 3), foco: 0, volta: 0 }
  }

  // Base: sombra de contato embaixo dos pés e um disco com marcas, como o de uma balança.
  private criarChao() {
    const m = new THREE.ShaderMaterial({
      transparent: true,
      depthWrite: false,
      uniforms: { uLinha: { value: new THREE.Color() }, uSombra: { value: new THREE.Color() }, uOuro: { value: new THREE.Color() }, uForca: { value: 0.4 }, uAbre: { value: 0 } },
      vertexShader: `varying vec2 vP; void main() { vP = position.xy; gl_Position = projectionMatrix * modelViewMatrix * vec4(position, 1.0); }`,
      fragmentShader: `
        uniform vec3 uLinha; uniform vec3 uSombra; uniform vec3 uOuro; uniform float uForca; uniform float uAbre;
        varying vec2 vP;
        void main() {
          float r = length(vP);
          float a = atan(vP.y, vP.x);
          float w = fwidth(r);
          float R = 46.0 * uAbre;
          float aro = 1.0 - smoothstep(0.18, 0.18 + w, abs(r - R));
          float fora = 1.0 - smoothstep(0.1, 0.1 + w, abs(r - R - 6.0));
          float g = a / 6.2831853 * 72.0;
          float marca = (1.0 - smoothstep(0.06, 0.12, abs(fract(g + 0.5) - 0.5))) * step(R + 1.2, r) * step(r, R + 3.6);
          vec2 pe = vec2(abs(vP.x) - 14.5, vP.y + 4.0);
          float sombra = exp(-dot(pe * vec2(0.115, 0.062), pe * vec2(0.115, 0.062))) + 0.35 * exp(-r * r / 900.0);
          float linha = max(max(aro, fora * 0.45), marca * 0.8) * uAbre;
          float alfa = max(linha, min(sombra, 1.0) * uForca);
          vec3 cor = mix(uSombra, mix(uLinha, uOuro, aro * 0.85), linha / max(alfa, 0.001));
          gl_FragColor = vec4(cor, alfa);
          #include <colorspace_fragment>
        }`,
    })
    const chao = new THREE.Mesh(new THREE.PlaneGeometry(140, 140), m)
    chao.rotation.x = -Math.PI / 2
    return chao
  }

  // ---------- o que a tela manda ----------

  // As cores vêm dos tokens do tema (index.css). Chamado de novo quando o tema muda.
  lerCores() {
    const css = getComputedStyle(document.documentElement)
    const cor = (nome: string) => new THREE.Color(css.getPropertyValue(`--color-${nome}`).trim() || 'gray')
    const [fundo, texto, apagado, borda, ouro, brasa, superficie, disciplina] = ['bg', 'text', 'text-muted', 'border', 'xp', 'forca', 'surface', 'disciplina'].map(cor)
    this.corDisciplina.copy(disciplina)
    const escuro = fundo.getHSL({ h: 0, s: 0, l: 0 }).l < 0.5
    const u = this.uniformes
    const claro = escuro ? texto : superficie
    const escuroBase = escuro ? fundo : texto
    // No tema claro o ouro dos textos é escuro demais para aparecer em cima do corpo.
    const aceso = ouro.clone()
    const { h, s: viva, l } = ouro.getHSL({ h: 0, s: 0, l: 0 }, THREE.SRGBColorSpace)
    aceso.setHSL(h, viva, Math.max(l, 0.55), THREE.SRGBColorSpace)
    u.uBrilho.value.copy(aceso)
    u.uBermuda.value.copy(escuroBase).lerp(apagado, 0.14)
    u.uSola.value.copy(claro).lerp(apagado, 0.25)
    u.uVisor.value.copy(escuroBase).multiplyScalar(0.45)
    u.uOlhoBranco.value.copy(claro).multiplyScalar(0.92)
    u.uCabelo.value.copy(escuroBase).lerp(apagado, 0.16)
    u.uIris.value.copy(escuroBase).lerp(ouro, 0.32)
    const mat = this.corpo.material
    if (this.estilo === 'humano') {
      // Tom de pele natural derivado dos tokens quentes do tema (sem hex fixo).
      u.uPele.value.copy(claro).lerp(brasa, 0.22).lerp(aceso, 0.18).multiplyScalar(0.76)
      u.uLabio.value.copy(u.uPele.value).lerp(brasa, 0.38)
      u.uSulco.value.copy(u.uPele.value).lerp(escuroBase, 0.45)
      u.uComRoupa.value = 1
      u.uSulcoForca.value = 0.28
      Object.assign(mat, { roughness: 0.68, metalness: 0.04, clearcoat: 0.08, wireframe: false, transparent: false, opacity: 1 })
    } else if (this.estilo === 'holograma') {
      u.uPele.value.copy(disciplina).lerp(aceso, 0.2)
      u.uCabelo.value.copy(disciplina).lerp(aceso, 0.35)
      u.uOlhoBranco.value.copy(disciplina)
      u.uIris.value.copy(aceso)
      u.uLabio.value.copy(u.uPele.value)
      u.uSulco.value.copy(disciplina).multiplyScalar(0.55)
      u.uBermuda.value.copy(disciplina).lerp(fundo, 0.3)
      u.uComRoupa.value = 0
      u.uSulcoForca.value = 0.15
      Object.assign(mat, { roughness: 0.25, metalness: 0.1, clearcoat: 0.35, wireframe: true, transparent: true, opacity: 0.48 })
    } else {
      // Grafite escuro esportivo com bermuda preta e cabelo fosco.
      u.uPele.value.copy(apagado).lerp(escuroBase, escuro ? 0.52 : 0.48)
      u.uLabio.value.copy(u.uPele.value).lerp(escuroBase, 0.18)
      u.uSulco.value.copy(escuroBase).lerp(apagado, 0.12)
      u.uComRoupa.value = 1
      u.uSulcoForca.value = 0.45
      Object.assign(mat, { roughness: 0.52, metalness: 0.28, clearcoat: 0.25, wireframe: false, transparent: false, opacity: 1 })
    }
    mat.needsUpdate = true
    this.definir()
    if (this.fantasma) this.fantasma.material.color.copy(disciplina)
    for (const s of SITIOS) {
      const f = this.fitas[s].malha.material.uniforms
      f.uCor.value.copy(aceso)
      f.uTraco.value.copy(escuroBase)
    }
    const c = this.chao.material.uniforms
    c.uLinha.value.copy(borda).lerp(apagado, 0.35)
    c.uOuro.value.copy(ouro)
    c.uSombra.value.copy(escuroBase).multiplyScalar(0.4)
    c.uForca.value = escuro ? 0.78 : 0.32
    // Luz de estúdio equilibrada: principal quente suave + preenchimento limpo + recorte dourado.
    this.luzes.principal.color.copy(new THREE.Color(1, 1, 1)).lerp(ouro, 0.08)
    this.luzes.principal.intensity = escuro ? 2.4 : 2.6
    this.luzes.contraOuro.color.copy(aceso)
    this.luzes.contraOuro.intensity = escuro ? 2.2 : 1.4
    this.luzes.contraBrasa.color.copy(claro).lerp(brasa, 0.25)
    this.luzes.contraBrasa.intensity = escuro ? 1.3 : 0.9
    this.luzes.ceu.color.copy(claro)
    this.luzes.ceu.groundColor.copy(superficie).lerp(fundo, 0.5)
    this.luzes.ceu.intensity = escuro ? 0.5 : 0.8
    this.cena.environmentIntensity = escuro ? 0.3 : 0.45
    this.renderizador.toneMappingExposure = escuro ? 1.02 : 1.04
    this.pedirQuadro()
  }

  // O corpo passa do que está na tela para o novo, sem pulo.
  mostrar(mistura: Mistura, medidos: Iterable<Sitio>) {
    this.medidos = new Set(medidos)
    this.origem = this.mistura
    this.destino = mistura
    this.transicao = this.parado ? 1 : 0
    if (this.parado) {
      this.mistura = mistura
      this.aplicarForma()
    }
    this.pedirQuadro()
  }

  escolher(s: Sitio | null) {
    if (s === this.escolhido) return
    this.escolhido = s
    this.giroMao = null
    this.inercia = 0
    if (s) this.fitas[s].volta = this.parado ? 1 : 0 // a fita dá a volta de novo
    this.calcularDestaque()
    this.enquadrar()
    this.pedirQuadro()
  }

  // margem: pixels de cada lado reservados para as etiquetas.
  redimensionar(largura: number, altura: number, margem: { lado: number; topo: number; base: number }) {
    if (largura === 0 || altura === 0) return
    this.margem = margem
    this.renderizador.setPixelRatio(Math.min(window.devicePixelRatio || 1, this.leve ? 1.25 : 2))
    this.renderizador.setSize(largura, altura, false)
    this.camera.aspect = largura / altura
    this.camera.updateProjectionMatrix()
    this.enquadrar()
    if (this.relogio === 0 || this.parado) Object.assign(this.cam, { y: this.alvoCam.y, dist: this.alvoCam.dist * (this.parado ? 1 : 1.12) })
    this.pedirQuadro()
  }

  definirVisivel(v: boolean) {
    this.visivel = v
    if (v) this.pedirQuadro()
  }

  descartar() {
    cancelAnimationFrame(this.quadro)
    this.visivel = false
    this.limpar.forEach((f) => f())
    this.cena.traverse((o) => {
      if (o instanceof THREE.Mesh) {
        o.geometry.dispose()
        ;(o.material as THREE.Material).dispose()
      }
    })
    this.cena.environment?.dispose()
    this.renderizador.dispose()
  }

  // ---------- câmera e gestos ----------

  private enquadrar() {
    const { clientWidth: w, clientHeight: h } = this.tela
    if (!w || !h) return
    const tan = Math.tan(THREE.MathUtils.degToRad(this.camera.fov / 2))
    const alt = this.modelo.altura * this.destino.escala
    // Distância para caber uma caixa de `a` x `l` cm na área livre das margens.
    const paraCaber = (l: number, a: number, m: { lado: number; topo: number; base: number }) => {
      const livreH = Math.max(80, h - m.topo - m.base)
      const livreW = Math.max(80, w - 2 * m.lado)
      return Math.max((a * h) / livreH, (l * h) / livreW) / (2 * tan)
    }
    if (!this.escolhido) {
      const dist = paraCaber(80 * this.destino.escala, alt + 6, this.margem)
      const desvio = ((this.margem.base - this.margem.topo) / h) * dist * tan
      this.alvoCam = { y: alt / 2 - desvio, dist, giro: 0 }
      return
    }
    const s = this.escolhido
    const p = this.centroDaFita(s)
    const membro = s.endsWith('_d') ? -1 : s.endsWith('_e') ? 1 : 0
    const largo = s === 'ombros' ? 78 : membro ? 50 : 70
    this.alvoCam = { y: p.y * this.destino.escala, dist: paraCaber(largo, largo * 0.95, { lado: 8, topo: 8, base: 8 }) + 12, giro: membro ? membro * -0.55 : 0.3 }
  }

  private centroDaFita(s: Sitio) {
    const p = this.modelo.pontosDoAnel(s, this.destino)
    const c = new THREE.Vector3()
    for (let i = 0; i < p.length; i += 3) c.add(new THREE.Vector3(p[i], p[i + 1], p[i + 2]))
    return c.divideScalar(p.length / 3)
  }

  private ligarGestos() {
    const el = this.tela
    let x = 0
    const descer = (e: PointerEvent) => {
      this.arrastando = true
      this.inercia = 0
      x = e.clientX
      this.giroMao = this.giro
      el.setPointerCapture(e.pointerId)
      this.pedirQuadro()
    }
    const mover = (e: PointerEvent) => {
      if (!this.arrastando) return
      const d = ((e.clientX - x) / Math.max(200, el.clientWidth)) * 4.2
      x = e.clientX
      this.giroMao = (this.giroMao ?? this.giro) + d
      this.inercia = d * 40
      this.pedirQuadro()
    }
    const soltar = () => {
      this.arrastando = false
      this.soltoEm = this.relogio
    }
    el.addEventListener('pointerdown', descer)
    el.addEventListener('pointermove', mover)
    el.addEventListener('pointerup', soltar)
    el.addEventListener('pointercancel', soltar)
    this.limpar.push(() => {
      el.removeEventListener('pointerdown', descer)
      el.removeEventListener('pointermove', mover)
      el.removeEventListener('pointerup', soltar)
      el.removeEventListener('pointercancel', soltar)
    })
  }

  // Gira pelo teclado (setas), para quem não arrasta.
  girar(passo: number) {
    this.giroMao = (this.giroMao ?? this.giro) + passo
    this.soltoEm = this.relogio
    if (this.parado) this.giro = this.giroMao
    this.pedirQuadro()
  }

  // Atalho de câmera: Frente, Lado ou Costas.
  definirAngulo(angulo: AnguloCorpo) {
    const alvo = angulo === 'lado' ? Math.PI / 2 : angulo === 'costas' ? Math.PI : 0
    this.giroMao = alvo
    this.inercia = 0
    this.soltoEm = this.relogio + 30
    if (this.parado) this.giro = alvo
    this.pedirQuadro()
  }

  definirEstilo(estilo: EstiloCorpo) {
    if (estilo === this.estilo) return
    this.estilo = estilo
    this.lerCores()
  }

  // Silhueta translúcida de uma medição anterior sobreposta ao corpo atual.
  definirComparacao(misturaAntes: Mistura | null) {
    if (!misturaAntes) {
      if (this.fantasma) this.fantasma.visible = false
      this.pedirQuadro()
      return
    }
    if (!this.fantasma) {
      const g = new THREE.BufferGeometry()
      g.setAttribute('position', new THREE.BufferAttribute(new Float32Array(this.modelo.n * 3), 3).setUsage(THREE.DynamicDrawUsage))
      g.setIndex(new THREE.BufferAttribute(this.modelo.faces, 1))
      const m = new THREE.MeshBasicMaterial({ color: this.corDisciplina, wireframe: true, transparent: true, opacity: 0.24, depthWrite: false })
      this.fantasma = new THREE.Mesh(g, m)
      this.fantasma.frustumCulled = false
      this.cena.add(this.fantasma)
    }
    this.modelo.posicoes(misturaAntes, this.fantasma.geometry.attributes.position.array as Float32Array)
    this.fantasma.geometry.attributes.position.needsUpdate = true
    this.fantasma.scale.setScalar(misturaAntes.escala)
    this.fantasma.rotation.y = this.giro
    this.fantasma.visible = true
    this.pedirQuadro()
  }

  // ---------- quadro a quadro ----------

  private pedirQuadro() {
    if (!this.visivel || this.quadro) return
    this.quadro = requestAnimationFrame((t) => {
      this.quadro = 0
      const passou = this.anterior ? (t - this.anterior) / 1000 : 0.016
      const dt = Math.min(0.05, passou)
      if (!this.parado) this.aliviar(passou)
      this.anterior = t
      this.avancar(dt)
      // Com "reduzir movimento", só desenha quando algo muda.
      if (!this.parado) this.pedirQuadro()
    })
  }

  // Celular que não acompanha (menos de 30 quadros por segundo) perde nitidez e as sombras das
  // luzes de trás, para o movimento continuar liso. Só acontece uma vez.
  private aliviar(passou: number) {
    if (this.leve || passou > 0.5) return // meio segundo parado é aba em segundo plano, não lentidão
    this.lentos = passou > 0.033 ? this.lentos + 1 : Math.max(0, this.lentos - 1)
    if (this.lentos < 40) return
    this.leve = true
    this.luzes.contraOuro.castShadow = this.luzes.contraBrasa.castShadow = false
    this.renderizador.setPixelRatio(Math.min(window.devicePixelRatio || 1, 1.25))
  }
  private leve = false
  private lentos = 0

  avancar(dt: number) {
    this.relogio += dt
    const u = this.uniformes
    const t = this.relogio
    if (!this.parado) {
      u.uRevela.value = suave(Math.min(1, Math.max(0, (t - 0.15) / 1.5)))
      u.uRespiro.value = Math.sin((t * 2 * Math.PI) / 4.2)
      u.uBalanco.value = 0.5 + 0.5 * Math.sin((t * 2 * Math.PI) / 9.5)
    }
    this.chao.material.uniforms.uAbre.value = this.parado ? 1 : suave(Math.min(1, t / 0.7))

    if (this.transicao < 1) {
      this.transicao = Math.min(1, this.transicao + dt / 0.9)
      this.mistura = interpolar(this.origem, this.destino, 1 - (1 - this.transicao) ** 3)
      this.aplicarForma()
    }
    this.animarDestaque(this.parado ? 1 : 1 - Math.exp(-7 * dt))

    // Giro: o dedo manda; parado há 6 s, volta a balançar devagar em volta do alvo.
    if (this.giroMao !== null && !this.arrastando && t - this.soltoEm > 6 && !this.parado) this.giroMao = null
    if (this.giroMao !== null) {
      if (!this.arrastando) {
        this.giroMao += this.inercia * dt
        this.inercia *= Math.exp(-3.5 * dt)
      }
      this.giro = MOLA(this.giro, this.giroMao, dt, 22)
    } else {
      const alvo = this.alvoCam.giro + (this.parado ? 0 : Math.sin((t * 2 * Math.PI) / 14) * (this.escolhido ? 0.12 : 0.34))
      // Volta pelo caminho mais curto depois de várias voltas inteiras.
      this.giro -= Math.round((this.giro - alvo) / (2 * Math.PI)) * 2 * Math.PI
      this.giro = this.parado ? alvo : MOLA(this.giro, alvo, dt, 2.4)
    }
    this.boneco.rotation.y = this.giro
    this.boneco.scale.setScalar(this.mistura.escala)
    if (this.fantasma?.visible) this.fantasma.rotation.y = this.giro

    const r = this.parado ? 1e3 : 3.6
    this.cam.y = MOLA(this.cam.y, this.alvoCam.y, dt, r)
    this.cam.dist = MOLA(this.cam.dist, this.alvoCam.dist, dt, r)
    let alvoX = 0
    if (this.escolhido) {
      const c = this.centroDaFita(this.escolhido).multiplyScalar(this.mistura.escala).applyAxisAngle(new THREE.Vector3(0, 1, 0), this.giro)
      alvoX = c.x
    }
    this.camX = MOLA(this.camX, alvoX, dt, r)
    this.camera.position.set(this.camX, this.cam.y + this.cam.dist * 0.055, this.cam.dist)
    this.camera.lookAt(this.camX, this.cam.y, 0)

    this.boneco.updateMatrixWorld(true)
    this.camera.updateMatrixWorld(true)
    const ancoras = {} as Record<Sitio, Ancora>
    for (const s of SITIOS) ancoras[s] = this.atualizarFita(s, dt)
    this.renderizador.render(this.cena, this.camera)
    this.aoDesenhar(ancoras, u.uRevela.value)
  }
  private camX = 0

  private aplicarForma() {
    const g = this.corpo.geometry
    this.modelo.posicoes(this.mistura, g.attributes.position.array as Float32Array)
    g.attributes.position.needsUpdate = true
    g.computeVertexNormals()
    this.costurarNormais()
    this.definir()
  }

  // Na emenda da imagem o vértice é duplo, e cada um só vê as faces do seu lado: sem juntar as
  // normais, apareceria um risco.
  private costurarNormais() {
    const nor = this.corpo.geometry.attributes.normal.array
    const { gemeos } = this.modelo
    for (let i = 0; i < gemeos.length; i += 2) for (let k = 0; k < 3; k++) nor[gemeos[i + 1] * 3 + k] += nor[gemeos[i] * 3 + k]
    for (let i = 0; i < gemeos.length; i += 2) for (let k = 0; k < 3; k++) nor[gemeos[i] * 3 + k] = nor[gemeos[i + 1] * 3 + k]
  }

  // Quanto cada vértice pertence à parte escolhida: a variação dela já diz quem mexe.
  private calcularDestaque() {
    const alvo = this.destaqueAlvo.fill(0)
    const s = this.escolhido
    if (!s) return
    const p = this.modelo.pontosDoAnel(s, this.destino)
    let y = 0
    for (let i = 1; i < p.length; i += 3) y += p[i] / (p.length / 3)
    const pos = this.corpo.geometry.attributes.position.array
    const faixa = s.startsWith('coxa') || s.startsWith('panturrilha') ? 7 : 5.5
    for (const v of this.modelo.local(s).indices) alvo[v] = Math.exp(-(((pos[v * 3 + 1] - y) / faixa) ** 2))
    if (!/_[de]$/.test(s) && s !== 'ombros')
      for (const b of ['braco_d', 'braco_e', 'antebraco_d', 'antebraco_e'] as const) for (const v of this.modelo.local(b).indices) alvo[v] = 0
  }

  private animarDestaque(k: number) {
    const attr = this.corpo.geometry.attributes.aDestaque as THREE.BufferAttribute
    const a = attr.array as Float32Array
    let mudou = false
    for (let i = 0; i < a.length; i++) {
      const d = this.destaqueAlvo[i] - a[i]
      if (Math.abs(d) > 0.004) {
        a[i] += d * k
        mudou = true
      }
    }
    if (mudou) attr.needsUpdate = true
  }

  // Refaz a fita sobre o corpo deste quadro (que respira e balança) e diz onde ela caiu na tela.
  private atualizarFita(s: Sitio, dt: number): Ancora {
    const f = this.fitas[s]
    const u = f.malha.material.uniforms
    const p = this.modelo.pontosDoAnel(s, this.mistura, this.uniformes.uRespiro.value, this.uniformes.uBalanco.value, f.pontos)
    const total = distribuir(p, f.curva)
    const c = f.curva

    let [cx, cy, cz] = [0, 0, 0]
    for (let i = 0; i < c.length; i += 3) {
      cx += c[i]
      cy += c[i + 1]
      cz += c[i + 2]
    }
    cx /= PONTOS_FITA
    cy /= PONTOS_FITA
    cz /= PONTOS_FITA
    // Normal do plano da fita (método de Newell): a largura da fita segue nessa direção.
    let [nx, ny, nz] = [0, 0, 0]
    for (let i = 0; i < c.length; i += 3) {
      const j = (i + 3) % c.length
      nx += (c[i + 1] - c[j + 1]) * (c[i + 2] + c[j + 2])
      ny += (c[i + 2] - c[j + 2]) * (c[i] + c[j])
      nz += (c[i] - c[j]) * (c[i + 1] + c[j + 1])
    }
    const nn = Math.hypot(nx, ny, nz) * (ny < 0 ? -1 : 1) || 1
    nx /= nn
    ny /= nn
    nz /= nn

    const escolhida = s === this.escolhido
    const revelada = this.uniformes.uRevela.value * this.modelo.altura > cy
    const medida = this.medidos.has(s)
    f.malha.visible = (medida || escolhida) && revelada
    f.foco = this.parado ? Number(escolhida) : MOLA(f.foco, Number(escolhida), dt, 8)
    if (f.malha.visible) f.volta = this.parado ? 1 : Math.min(1, f.volta + dt / (escolhida ? 0.9 : 0.7))
    u.uFoco.value = f.foco
    u.uVolta.value = 1 - (1 - f.volta) ** 3
    u.uTotal.value = total * this.mistura.escala
    u.uApaga.value = MOLA(u.uApaga.value, this.escolhido && !escolhida ? 0.28 : 1, this.parado ? 1e3 : dt, 8)

    const meia = (LARGURA_FITA + (LARGURA_ESCOLHIDA - LARGURA_FITA) * f.foco) / 2
    const pos = f.malha.geometry.attributes.position as THREE.BufferAttribute
    const uv = f.malha.geometry.attributes.uv as THREE.BufferAttribute
    const ancora: Ancora = { esqX: Infinity, esqY: 0, dirX: -Infinity, dirY: 0 }
    const v = new THREE.Vector3()
    const { clientWidth: w, clientHeight: h } = this.tela
    for (let i = 0; i <= PONTOS_FITA; i++) {
      const j = (i % PONTOS_FITA) * 3
      const [dx, dy, dz] = [c[j] - cx, c[j + 1] - cy, c[j + 2] - cz]
      const k = 1 + (FOLGA + 0.25 * f.foco) / (Math.hypot(dx, dy, dz) || 1)
      const [x, y, z] = [cx + dx * k, cy + dy * k, cz + dz * k]
      pos.setXYZ(i * 2, x - nx * meia, y - ny * meia, z - nz * meia)
      pos.setXYZ(i * 2 + 1, x + nx * meia, y + ny * meia, z + nz * meia)
      const cm = (i / PONTOS_FITA) * total * this.mistura.escala
      uv.setXY(i * 2, cm, 0)
      uv.setXY(i * 2 + 1, cm, 1)
      if (i % 3 === 0) {
        v.set(x, y, z).applyMatrix4(this.boneco.matrixWorld).project(this.camera)
        const sx = ((v.x + 1) / 2) * w
        const sy = ((1 - v.y) / 2) * h
        if (sx < ancora.esqX) [ancora.esqX, ancora.esqY] = [sx, sy]
        if (sx > ancora.dirX) [ancora.dirX, ancora.dirY] = [sx, sy]
      }
    }
    pos.needsUpdate = uv.needsUpdate = true
    return ancora
  }
}

// Espalha os pontos do anel em PONTOS_FITA pontos com a mesma distância entre si, começando
// na frente do corpo, e arredonda os cantos. Devolve o comprimento da volta.
function distribuir(p: Float32Array, saida: Float32Array): number {
  const n = p.length / 3
  let inicio = 0
  for (let i = 1; i < n; i++) if (p[i * 3 + 2] > p[inicio * 3 + 2]) inicio = i
  const em = (i: number) => ((inicio + i) % n) * 3
  let total = 0
  for (let i = 0; i < n; i++) total += Math.hypot(p[em(i + 1)] - p[em(i)], p[em(i + 1) + 1] - p[em(i) + 1], p[em(i + 1) + 2] - p[em(i) + 2])
  let [i, feito] = [0, 0]
  let lado = Math.hypot(p[em(1)] - p[em(0)], p[em(1) + 1] - p[em(0) + 1], p[em(1) + 2] - p[em(0) + 2])
  for (let k = 0; k < PONTOS_FITA; k++) {
    const alvo = (k / PONTOS_FITA) * total
    while (feito + lado < alvo && i < n - 1) {
      feito += lado
      i++
      lado = Math.hypot(p[em(i + 1)] - p[em(i)], p[em(i + 1) + 1] - p[em(i) + 1], p[em(i + 1) + 2] - p[em(i) + 2])
    }
    const t = lado > 0 ? (alvo - feito) / lado : 0
    for (let e = 0; e < 3; e++) saida[k * 3 + e] = p[em(i) + e] + t * (p[em(i + 1) + e] - p[em(i) + e])
  }
  for (let volta = 0; volta < 3; volta++) {
    const c = saida.slice()
    for (let k = 0; k < PONTOS_FITA; k++) {
      const a = ((k + PONTOS_FITA - 1) % PONTOS_FITA) * 3
      const b = ((k + 1) % PONTOS_FITA) * 3
      for (let e = 0; e < 3; e++) saida[k * 3 + e] = (c[a + e] + 2 * c[k * 3 + e] + c[b + e]) / 4
    }
  }
  return total
}
