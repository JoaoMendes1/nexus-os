"""Gera client/src/corpo/modelo/: corpo.bin (o corpo 3D da tela Corpo) e relevo.webp (os músculos).

Uso:  python3 -I scripts/corpo/gerar.py <pasta mpfb2> client/src/corpo/modelo

A malha e as variações vêm do MakeHuman (MPFB2), em domínio público (CC0 1.0). A pasta mpfb2
é a `anny/data/mpfb2` de dentro do pacote `anny` do PyPI (só os dados são usados):

    pip download anny==0.6.2 --no-deps && unzip anny-*.whl -d anny

O que o script faz, uma vez só, para o navegador não precisar fazer:
  1. monta um corpo adulto masculino atlético e o põe em pé, com os braços soltos, mantendo o
     rosto humano real do MakeHuman com globos oculares, cabelo curto esculpido e tênis;
  2. guarda as variações: mais ou menos músculo, mais ou menos gordura, e o engrossar de cada
     parte medida (uma variação por medida, que só mexe naquela altura do corpo);
  3. acha por onde a fita métrica passa em cada medida (pontos sobre a malha);
  4. tabela o contorno de cada medida e o volume para uma grade de músculo x gordura, que o
     app usa para chutar o corpo antes do ajuste fino;
  5. assa o relevo dos músculos, desenhado em musculos.py, numa imagem em tons de cinza.

Só depende de numpy e pillow.
"""

import gzip
import json
import struct
import sys
from pathlib import Path

import numpy as np
from PIL import Image

sys.path.insert(0, str(Path(__file__).parent))  # o -I tira a pasta do script do caminho
import musculos  # noqa: E402

PASTA, SAIDA = Path(sys.argv[1]), Path(sys.argv[2])
N_CORPO = 13380  # os vértices seguintes do base.obj são roupas-guia e cubos de articulação
DM = 10.0  # o MakeHuman mede em decímetros; o arquivo sai em centímetros
PASSO_BASE = 0.005  # cm por unidade, posições (int16)
PASSO_DELTA = 0.02  # cm por unidade, variações (int16)
PASSO_UV = 1 / 8192
RELEVO = (768, 864)  # largura e altura da imagem dos músculos
RELEVO_CM = 1.2  # quanto vale o branco da imagem


# ---------- leitura ----------


def ler_obj():
    verts, uvs, quads, grupos, grupo = [], [], [], {}, None
    quads_olho = {"l": [], "r": []}
    for linha in (PASTA / "3dobjs/base.obj").read_text().splitlines():
        p = linha.split()
        if not p:
            continue
        if p[0] == "v":
            verts.append([float(x) for x in p[1:4]])
        elif p[0] == "vt":
            uvs.append([float(x) for x in p[1:3]])
        elif p[0] == "g":
            grupo = p[1]
        elif p[0] == "f":
            f = [tuple(int(n) - 1 for n in x.split("/")) for x in p[1:]]
            grupos.setdefault(grupo, set()).update(v for v, _ in f)
            if grupo == "body":
                quads.append(f)
            elif grupo == "helper-l-eye":
                quads_olho["l"].append(f)
            elif grupo == "helper-r-eye":
                quads_olho["r"].append(f)
    return np.array(verts), np.array(uvs), quads, quads_olho, {g: sorted(v) for g, v in grupos.items()}


def alvo(nome):
    """Um .target do MakeHuman: deslocamento de cada vértice (zero onde não aparece)."""
    d = np.zeros((TOTAL, 3))
    with gzip.open(PASTA / "targets" / f"{nome}.target.gz", "rt") as f:
        for linha in f:
            p = linha.split()
            if len(p) == 4 and not linha.startswith("#"):
                d[int(p[0])] = [float(x) for x in p[1:]]
    return d


BASE, UVS, QUADS, QUADS_OLHO, GRUPOS = ler_obj()
TOTAL = len(BASE)


def universal(musculo, gordura):
    m = alvo(f"macrodetails/universal-male-young-{musculo}muscle-{gordura}weight")
    p = alvo(f"macrodetails/proportions/male-young-{musculo}muscle-{gordura}weight-idealproportions")
    return m + 0.8 * p


media = universal("average", "average")
forte = universal("max", "average")
racas = sum(alvo(f"macrodetails/{r}-male-young") for r in ("african", "asian", "caucasian")) / 3
# Neutro: acima da média de músculo, que é de quem treina.
NEUTRO_MUSCULO = 0.55
neutro = BASE + racas + media + NEUTRO_MUSCULO * (forte - media)
macros = {
    "musculo+": (1 - NEUTRO_MUSCULO) * (forte - media),
    "musculo-": universal("min", "average") - media - NEUTRO_MUSCULO * (forte - media),
    "gordura+": universal("average", "max") - media,
    "gordura-": universal("average", "min") - media,
}


def junta(nome):
    return neutro[GRUPOS[f"joint-{nome}"]].mean(0)


# ---------- pose ----------
# Skinning linear: cada vértice segue a média das juntas que o puxam. Como a pose é fixa, a
# transformação de cada vértice também é, e vale para as variações (só a parte que gira).

pesos_rig = json.loads((PASTA / "rigs/standard/weights.default.json").read_text())["weights"]


def rot(eixo, graus):
    e = np.asarray(eixo, float)
    e = e / np.linalg.norm(e)
    a = np.radians(graus)
    k = np.array([[0, -e[2], e[1]], [e[2], 0, -e[0]], [-e[1], e[0], 0]])
    return np.eye(3) + np.sin(a) * k + (1 - np.cos(a)) * k @ k


def osso_do_grupo(nome):
    lado = {"L": "l", "R": "r"}.get(nome.split(".")[-1], "")
    n = nome.split(".")[0]
    if n.startswith("finger"):
        return f"{lado}-{n}"
    for prefixo, osso in (
        ("clavicle", "clavicula"), ("shoulder", "clavicula"), ("upperarm", "braco"), ("lowerarm", "antebraco"),
        ("wrist", "mao"), ("metacarpal", "mao"), ("upperleg", "coxa"), ("lowerleg", "canela"), ("foot", "pe"), ("toe", "pe"),
    ):
        if n.startswith(prefixo):
            return f"{lado}-{osso}"
    if n.startswith("neck"):
        return "pescoco"
    if n.startswith(("spine", "root", "pelvis", "breast")):
        return "torax" if n in ("spine01", "spine02", "breast") else "tronco"
    return "cabeca"


OSSOS = {"tronco": (None, "pelvis"), "torax": ("tronco", "spine-2"), "pescoco": ("torax", "neck"), "cabeca": ("pescoco", "head")}
for l in "lr":
    OSSOS |= {
        f"{l}-clavicula": ("torax", f"{l}-clavicle"), f"{l}-braco": (f"{l}-clavicula", f"{l}-shoulder"),
        f"{l}-antebraco": (f"{l}-braco", f"{l}-elbow"), f"{l}-mao": (f"{l}-antebraco", f"{l}-hand"),
        f"{l}-coxa": ("tronco", f"{l}-upper-leg"), f"{l}-canela": (f"{l}-coxa", f"{l}-knee"), f"{l}-pe": (f"{l}-canela", f"{l}-ankle"),
    }
    for d in range(1, 6):
        for s in range(1, 4):
            OSSOS[f"{l}-finger{d}-{s}"] = (f"{l}-mao" if s == 1 else f"{l}-finger{d}-{s - 1}", f"{l}-finger-{d}-{s}")

PESO = {o: np.zeros(TOTAL) for o in OSSOS}
for grupo, lista in pesos_rig.items():
    o = osso_do_grupo(grupo)
    for i, w in lista:
        PESO[o][i] += w
soma = sum(PESO.values())
soma[soma == 0] = 1
for o in PESO:
    PESO[o] /= soma


GIRO_MAO = 5  # palmas viradas para as coxas


def giros_da_pose(balanco=0.0):
    """Rotação de cada junta. balanco=1 é a outra ponta do movimento parado (peso do corpo
    trocando de perna, cabeça e braços acompanhando)."""
    b = balanco
    g = {}
    for l, s in (("l", 1), ("r", -1)):
        g[f"{l}-clavicula"] = rot([0, 0, 1], -s * 5)
        g[f"{l}-braco"] = rot([1, 0, 0], 2 + 2.0 * b * s) @ rot([0, 0, 1], -s * (24 - 1.2 * b))
        g[f"{l}-antebraco"] = rot([0, 0, 1], -s * 13) @ rot([1, 0, 0], 20 - 2.0 * b)
        eixo = junta(f"{l}-hand") - junta(f"{l}-elbow")
        g[f"{l}-mao"] = rot([0, 0, 1], s * 4) @ rot([1, 0, 0], 8) @ rot(eixo, -s * GIRO_MAO)
        g[f"{l}-coxa"] = rot([0, 0, 1], -s * 1.5)
        for d in range(1, 6):
            for f in range(1, 4):
                nome = f"{l}-finger{d}-{f}"
                if d == 1:
                    g[nome] = rot([0, 1, 0], -s * 5)
                    continue
                # Curva o dedo para a palma: eixo que passa pelos nós da mão.
                nos = junta(f"{l}-finger-5-1") - junta(f"{l}-finger-2-1")
                g[nome] = rot(nos, s * (20 + 4 * (d - 2)) * (1 if f == 1 else 1.5))
    g["torax"] = rot([0, 1, 0], 2.2 * b) @ rot([0, 0, 1], 0.8 * b)
    g["cabeca"] = rot([0, 1, 0], -4 * b) @ rot([1, 0, 0], 1.0 * b)
    return g


def matrizes(balanco=0.0):
    giros, m = giros_da_pose(balanco), {}
    for o, (pai, j) in OSSOS.items():
        p = junta(j)
        r = giros.get(o, np.eye(3))
        local = np.eye(4)
        local[:3, :3] = r
        local[:3, 3] = p - r @ p
        m[o] = local if pai is None else m[pai] @ local
    return m, sum(PESO[o][:, None, None] * m[o] for o in OSSOS)


M_OSSO, M = matrizes()


def posar(v, m=M):
    return np.einsum("nij,nj->ni", m[:, :3, :3], v) + m[:, :3, 3]


def girar(d):
    return np.einsum("nij,nj->ni", M[:, :3, :3], d)


def junta_posada(nome, osso):
    return (M_OSSO[osso] @ np.append(junta(nome), 1))[:3]


# ---------- corpo final: pele + rosto humano real, olhos, cabelo curto e tênis ----------

NEUTRO = neutro * DM
j_neck, j_head, j_pe = junta("neck") * DM, junta("head") * DM, junta("l-ankle") * DM
j_olho_l, j_olho_r = junta("l-eye") * DM, junta("r-eye") * DM
j_boca = junta("mouth") * DM


def casca(pontos, centro, estica, colunas, linhas, sigma):
    """Superfície lisa e fechada que envolve os pontos, vista do centro. sigma (graus) é o
    tamanho do detalhe que some: nariz, orelha e dedo somem, queixo e calcanhar ficam."""
    az = np.linspace(-np.pi, np.pi, colunas + 1)
    el = np.linspace(-np.pi / 2, np.pi / 2, linhas)
    a, e = (x.ravel() for x in np.meshgrid(az, el))
    dirs = np.stack([np.cos(e) * np.sin(a), np.sin(e), np.cos(e) * np.cos(a)], 1)
    q = (pontos - centro) / estica
    r = np.linalg.norm(q, axis=1)
    cos = dirs @ (q / r[:, None]).T
    raio = np.where(cos > np.cos(np.radians(9)), r, 0).max(1)
    area = np.cos(e) + 0.02
    k = np.exp((dirs @ dirs.T - 1) / np.radians(sigma) ** 2) * area * (raio > 0)
    raio = (k @ raio) / k.sum(1)
    v = centro + dirs * raio[:, None] * estica
    idx = np.arange(len(a)).reshape(linhas, colunas + 1)
    p, q, r, t = idx[:-1, :-1].ravel(), idx[:-1, 1:].ravel(), idx[1:, 1:].ravel(), idx[1:, :-1].ravel()
    faces = np.concatenate([np.stack([p, q, r], 1), np.stack([p, r, t], 1)])
    gemeos = [(idx[i, -1], idx[i, 0]) for i in range(linhas)]  # a emenda de trás
    return v, np.stack([a, e], 1), faces, gemeos


def desamassar_mapa():
    """No umbigo e nos mamilos o mapa do MakeHuman é espremido (tinha detalhe ali) e o relevo
    sairia em cacos. Refaz o mapa nesses lugares para ele seguir as distâncias do corpo."""
    onde = [(0, 24), MAMILO, MAMILO * [-1, 1]]
    for x, y in onde:
        perto = (np.hypot(NEUTRO[:, 0] - x, NEUTRO[:, 1] - y) < 5) & (NEUTRO[:, 2] > 5)
        lados = {}  # (ponto do mapa, vizinho) -> peso: cotangente dos ângulos opostos
        for f in QUADS:
            if not any(perto[v] for v, _ in f):
                continue
            for t in [f[:3], [f[0], *f[2:]]] if len(f) == 4 else [f]:
                for i in range(3):
                    a, b, c = t[i], t[i - 1], t[i - 2]
                    p, q = NEUTRO[a[0]] - NEUTRO[c[0]], NEUTRO[b[0]] - NEUTRO[c[0]]
                    w = max(0.02, p @ q / (np.linalg.norm(np.cross(p, q)) + 1e-9))
                    for m, n in ((a, b), (b, a)):
                        if perto[m[0]]:
                            lados[m[1], n[1]] = lados.get((m[1], n[1]), 0) + w
        i, j = np.array(list(lados)).T
        w = np.array(list(lados.values()))
        soma_w = np.bincount(i, w, len(UVS))
        meus = np.unique(i)
        for _ in range(3000):
            novo_uv = np.stack([np.bincount(i, w * UVS[j, k], len(UVS)) for k in range(2)], 1)
            UVS[meus] = novo_uv[meus] / soma_w[meus, None]


bico = np.argmin(np.linalg.norm(UVS[[t for f in QUADS for _, t in f]] - [445 / 1024, 1 - 311 / 1024], axis=1))
MAMILO = np.abs(NEUTRO[[v for f in QUADS for v, _ in f][bico]][:2])
desamassar_mapa()

# Mantém a cabeça humana real do MakeHuman; só recorta a sola dos pés para os tênis.
corpo = NEUTRO[:N_CORPO]
sem_braco = np.abs(corpo[:, 0]) < 15
e_rosto = sem_braco & (corpo[:, 1] > j_neck[1] + 2.5) & (corpo[:, 2] > j_head[2] + 3.5) & (np.abs(corpo[:, 0]) < 10.0)
fora = corpo[:, 1] < j_pe[1] - 4.5

vertices, pele, tris = {}, [], []
U0, U1, V0, V1 = 0.0, 0.76, 0.13, 0.985  # o pedaço do mapa do MakeHuman que tem tronco, braços e pernas


def ilha_do_tronco():
    """Quais pontos do mapa têm relevo: o pedaço do tronco e o que fica solto dentro dele
    (umbigo). Mãos, pés e cabeça são outros pedaços."""
    ilha = np.arange(len(UVS))
    pares = np.array([(f[i][1], f[i - 1][1]) for f in QUADS for i in range(len(f))])
    while True:
        nova = ilha.copy()
        np.minimum.at(nova, pares[:, 0], ilha[pares[:, 1]])
        np.minimum.at(nova, pares[:, 1], ilha[pares[:, 0]])
        if (nova == ilha).all():
            break
        ilha = nova
    y, z = junta("pelvis")[1] * DM, j_neck[1]
    return np.isin(ilha, ilha[[t for f in QUADS for v, t in f if y < NEUTRO[v][1] < z - 5 and abs(NEUTRO[v][0]) < 15]])


NO_TRONCO = ilha_do_tronco()


def vertice(v, t):
    """Um vértice por par (posição, lugar no mapa): na costura do mapa ele se repete."""
    if e_rosto[v]:
        # Coordenadas faciais em cm (normalizadas por 20) para sobrancelhas e lábios no shader.
        u = np.array([corpo[v, 0] / 20.0, (corpo[v, 1] - j_olho_l[1]) / 20.0]).round(5)
    elif NO_TRONCO[t]:
        u = ((UVS[t] - [U0, V0]) / [U1 - U0, V1 - V0]).round(5)
    else:
        u = np.zeros(2)  # mão, pé e nuca: sem relevo muscular
    chave = (v, *u)
    if chave not in vertices:
        vertices[chave] = len(vertices)
        pele.append((v, u))
    return vertices[chave]


for f in QUADS:
    if any(v >= N_CORPO or fora[v] for v, _ in f):
        continue
    f = [vertice(*x) for x in f]
    tris.append((f[0], f[1], f[2]))
    if len(f) == 4:
        tris.append((f[0], f[2], f[3]))
usados = np.array([v for v, _ in pele])
UV = np.array([u for _, u in pele])
primeiro, GEMEOS = {}, []
for i, v in enumerate(usados):
    if v in primeiro:
        GEMEOS.append((i, primeiro[v]))
    else:
        primeiro[v] = i
N_PELE = len(usados)

V = posar(neutro)[usados] * DM
P = {o: w[usados] for o, w in PESO.items()}
MACRO = {n: girar(d)[usados] * DM for n, d in macros.items()}
_, M_BAL = matrizes(1.0)
BONES_BAL, _ = matrizes(1.0)
BALANCO = (posar(neutro, M_BAL) - posar(neutro))[usados] * DM

def construir_cabelo():
    """Cabelo curto atlético esculpido sobre o couro cabeludo do MakeHuman, com volume no topo
    e degradê suave nas laterais e na nuca."""
    ax = np.abs(corpo[:, 0])
    y, z = corpo[:, 1], corpo[:, 2]
    y_olho = j_olho_l[1]
    z_cab = j_head[2]
    # Linha da testa alta + têmporas + acima/atrás das orelhas + nuca.
    frente = y > (y_olho + 4.3 + 0.055 * ax * ax)
    lateral = (z < j_olho_l[2] - 2.4) & (y > y_olho + 0.2 - 0.18 * np.maximum(0.0, z_cab + 4.5 - z))
    nuca = (z < z_cab + 1.5) & (y > j_neck[1] + 5.8)
    no_couro = (ax < 11.5) & (y > j_neck[1] + 5.5) & (frente | lateral | nuca)

    # Distância suave até a borda do couro cabeludo, para o cabelo afinar na linha do corte.
    centro = np.array([0.0, j_head[1] + 5.2, z_cab + 2.2])
    mapa_idx, pts, f_cabelo = {}, [], []
    for f in QUADS:
        vs = [v for v, _ in f]
        if any(v >= N_CORPO or not no_couro[v] for v in vs):
            continue
        loc = []
        for v in vs:
            if v not in mapa_idx:
                mapa_idx[v] = len(pts)
                pts.append(v)
            loc.append(mapa_idx[v])
        f_cabelo.append((loc[0], loc[1], loc[2]))
        if len(loc) == 4:
            f_cabelo.append((loc[0], loc[2], loc[3]))

    orig = np.array(pts)
    p = corpo[orig].copy()
    d = p - centro
    n = d / (np.linalg.norm(d, axis=1, keepdims=True) + 1e-9)
    # Volume maior no topo/coroa e bem rente nas laterais e nuca (corte degradê curto).
    topo = np.clip((p[:, 1] - (y_olho + 3.5)) / 7.5, 0.0, 1.0)
    borda_frente = np.clip((p[:, 1] - (y_olho + 4.0 + 0.055 * np.abs(p[:, 0]) ** 2)) / 2.2, 0.0, 1.0)
    borda_nuca = np.clip((p[:, 1] - (j_neck[1] + 5.8)) / 2.5, 0.0, 1.0)
    borda = np.where(p[:, 2] > z_cab + 4.0, borda_frente, borda_nuca)
    espessura = 0.22 + (0.85 * topo + 0.22 * (1.0 - topo)) * np.sqrt(np.clip(borda, 0.05, 1.0))
    p = p + n * espessura[:, None]
    uv = np.stack([p[:, 0] / 20.0, (p[:, 1] - y_olho) / 20.0], 1)
    return p, uv, np.array(f_cabelo), [], orig


def construir_olhos():
    """Globos oculares do MakeHuman (helper-l-eye e helper-r-eye), com UV centrado na íris."""
    mapa_idx, pts, f_olhos, uvs = {}, [], [], []
    for lado, j_olho in (("l", j_olho_l), ("r", j_olho_r)):
        for f in QUADS_OLHO[lado]:
            vs = [v for v, _ in f]
            loc = []
            for v in vs:
                if v not in mapa_idx:
                    mapa_idx[v] = len(pts)
                    pts.append(v)
                    rel = NEUTRO[v] - j_olho
                    # Na frente do olho (+Z), UV é (dx, dy) / raio; atrás fica fora do círculo.
                    if rel[2] > 0.15:
                        uvs.append([rel[0] / 1.25, rel[1] / 1.25])
                    else:
                        uvs.append([2.0, 2.0])
                loc.append(mapa_idx[v])
            f_olhos.append((loc[0], loc[1], loc[2]))
            if len(loc) == 4:
                f_olhos.append((loc[0], loc[2], loc[3]))
    orig = np.array(pts)
    return NEUTRO[orig], np.array(uvs), np.array(f_olhos), [], orig


pecas = [
    ("cabeca", 4, construir_olhos()),
    ("cabeca", 5, construir_cabelo()),
]
for l, s in (("l", 1), ("r", -1)):
    pe = (corpo[:, 0] * s > 0) & (corpo[:, 1] < j_pe[1] + 1)
    alto = corpo[pe]
    v, uv, f, g = casca(alto, np.array([s * j_pe[0], j_pe[1] - 3.5, j_pe[2] + 6.0]), np.array([1, 0.9, 2.1]), 48, 32, 9)
    v[:, [0, 2]] = (v[:, [0, 2]] - [s * j_pe[0], j_pe[2] + 6.0]) * 1.06 + [s * j_pe[0], j_pe[2] + 6.0]
    v[:, 1] = np.maximum(v[:, 1], alto[:, 1].min() - 0.8)
    pecas.append((f"{l}-pe", 3, (v, uv, f, g, np.nonzero(pe)[0])))

partes_pele = np.where(e_rosto[usados], 2, 0)
PARTES = [partes_pele]
for osso, cod_parte, (v, uv, f, g, origem) in pecas:
    m, m2 = M_OSSO[osso], BONES_BAL[osso]
    v = v / DM
    pos = v @ m[:3, :3].T + m[:3, 3]
    inicio = len(V)
    GEMEOS += [(a + inicio, b + inicio) for a, b in g]
    tris += [tuple(x) for x in f + inicio]
    V = np.concatenate([V, pos * DM])
    UV = np.concatenate([UV, uv])
    BALANCO = np.concatenate([BALANCO, (v @ m2[:3, :3].T + m2[:3, 3] - pos) * DM])
    for n, d in macros.items():
        junto = girar(d)[origem].mean(0) * DM
        MACRO[n] = np.concatenate([MACRO[n], np.tile(junto, (len(v), 1))])
    for o in P:
        P[o] = np.concatenate([P[o], np.full(len(v), float(o == osso))])
    PARTES.append(np.full(len(v), cod_parte))
PARTES = np.concatenate(PARTES)
GEMEOS = np.array(GEMEOS)
TRIS = np.array(tris)
e_pele = (PARTES == 0) | (PARTES == 2)

chao = V[:, 1].min()
V[:, 1] -= chao
ALTURA = V[:, 1].max()
for n, d in MACRO.items():
    # A altura é fixada pelo app: a variação não pode crescer nem afundar o corpo.
    v = V + d
    v = (v - [0, v[:, 1].min(), 0]) * (ALTURA / (v[:, 1].max() - v[:, 1].min()))
    MACRO[n] = v - V


def ponto(nome, osso):
    return junta_posada(nome, osso) * DM - [0, chao, 0]


# ---------- por onde a fita passa ----------

braco = P["l-braco"] + P["l-antebraco"] + P["l-mao"] + sum(P[f"l-finger{d}-{s}"] for d in range(1, 6) for s in range(1, 4))
braco_r = P["r-braco"] + P["r-antebraco"] + P["r-mao"] + sum(P[f"r-finger{d}-{s}"] for d in range(1, 6) for s in range(1, 4))
PARTE = {
    "corpo": e_pele,
    "tronco": e_pele & (braco < 0.5) & (braco_r < 0.5),
    "l-braco": braco > 0.35, "r-braco": braco_r > 0.35,
    "l-perna": (V[:, 0] > 0) & (braco < 0.05), "r-perna": (V[:, 0] < 0) & (braco_r < 0.05),
}


def fatia(v, p, n, parte):
    """Corta a malha pelo plano e devolve o contorno convexo (é assim que a fita se apoia):
    lista de (vértice a, vértice b, t) em ordem, com a posição em a + t(b - a)."""
    n = n / np.linalg.norm(n)
    d = (v - p) @ n
    ok = PARTE[parte]
    ar = np.concatenate([TRIS[:, [0, 1]], TRIS[:, [1, 2]], TRIS[:, [2, 0]]])
    ar = np.unique(np.sort(ar, 1), axis=0)
    ar = ar[ok[ar].all(1) & (d[ar[:, 0]] * d[ar[:, 1]] < 0)]
    t = d[ar[:, 0]] / (d[ar[:, 0]] - d[ar[:, 1]])
    pts = v[ar[:, 0]] + t[:, None] * (v[ar[:, 1]] - v[ar[:, 0]])
    u = np.cross(n, [0, 0, 1.0])
    u /= np.linalg.norm(u)
    w = np.cross(n, u)
    xy = np.stack([pts @ u, pts @ w], 1)
    ordem = sorted(range(len(xy)), key=lambda i: tuple(xy[i]))

    def curva(o, a, b):
        (ax, ay), (bx, by) = xy[a] - xy[o], xy[b] - xy[o]
        return ax * by - ay * bx

    def meia(idx):
        c = []
        for i in idx:
            while len(c) > 1 and curva(c[-2], c[-1], i) <= 1e-9:
                c.pop()
            c.append(i)
        return c[:-1]

    casco = meia(ordem) + meia(ordem[::-1])
    return ar[casco], t[casco]


def contorno(v, anel):
    a, t = anel
    p = v[a[:, 0]] + t[:, None] * (v[a[:, 1]] - v[a[:, 0]])
    return np.linalg.norm(p - np.roll(p, -1, 0), axis=1).sum()


def perfil(v, ys, parte):
    return [contorno(v, fatia(v, np.array([0, y, 0]), np.array([0, 1.0, 0]), parte)) for y in ys]


y_ombro = ponto("l-shoulder", "l-braco")[1]
y_pescoco = ponto("neck", "pescoco")[1]
y_cabeca = ponto("head", "cabeca")[1]
y_virilha = ponto("l-upper-leg", "l-coxa")[1]
y_pelve = ponto("pelvis", "tronco")[1]

ys = np.arange(y_virilha - 12, y_ombro - 8, 0.5)
per = np.array(perfil(V, ys, "tronco"))
faixa = lambda a, b: (ys > a) & (ys < b)
f_cint = faixa(y_pelve + 8, y_ombro - 22)
Y_CINTURA = ys[f_cint][per[f_cint].argmin()]
f_quad = faixa(y_virilha - 9, y_pelve + 2)
Y_QUADRIL = ys[f_quad][per[f_quad].argmax()]
f_peito = faixa(y_ombro - 18, y_ombro - 9)
Y_PEITO = ys[f_peito][per[f_peito].argmax()]
Y_ABDOMEN = Y_CINTURA - 0.42 * (Y_CINTURA - Y_QUADRIL)
Y_OMBROS = y_ombro - 2.5
Y_PESC = y_pescoco + 0.55 * (y_cabeca - y_pescoco)
if "--perfil" in sys.argv:
    print(dict(altura=ALTURA, ombro=y_ombro, pescoco=y_pescoco, cabeca=y_cabeca, virilha=y_virilha, pelve=y_pelve,
               cintura=Y_CINTURA, quadril=Y_QUADRIL, peito=Y_PEITO, abdomen=Y_ABDOMEN))

cima = np.array([0, 1.0, 0])
SITIOS = {
    "pescoco": (np.array([0, Y_PESC, 0]), np.array([0, 1, 0.28]), "tronco"),
    "ombros": (np.array([0, Y_OMBROS, 0]), cima, "corpo"),
    "peito": (np.array([0, Y_PEITO, 0]), cima, "tronco"),
    "cintura": (np.array([0, Y_CINTURA, 0]), cima, "tronco"),
    "abdomen": (np.array([0, Y_ABDOMEN, 0]), cima, "tronco"),
    "quadril": (np.array([0, Y_QUADRIL, 0]), cima, "tronco"),
}
EIXOS = {}
for l, lado in (("l", "e"), ("r", "d")):
    omb, cot, mao = ponto(f"{l}-shoulder", f"{l}-braco"), ponto(f"{l}-elbow", f"{l}-antebraco"), ponto(f"{l}-hand", f"{l}-mao")
    qua, joe, tor = ponto(f"{l}-upper-leg", f"{l}-coxa"), ponto(f"{l}-knee", f"{l}-canela"), ponto(f"{l}-ankle", f"{l}-pe")
    for nome, a, b, f, parte in (
        ("braco", omb, cot, 0.56, "braco"), ("antebraco", cot, mao, 0.24, "braco"),
        ("coxa", qua, joe, 0.40, "perna"), ("panturrilha", joe, tor, 0.30, "perna"),
    ):
        eixo = b - a
        SITIOS[f"{nome}_{lado}"] = (a + f * eixo, eixo * [1, 1, 1] if parte == "braco" else cima, f"{l}-{parte}")
        EIXOS[f"{nome}_{lado}"] = (a, b, f)

ANEIS = {n: fatia(V, *s) for n, s in SITIOS.items()}

# ---------- variações de cada medida ----------


def morro(x, a, m, b):
    """0 em a, 1 em m, 0 em b, com subida e descida suaves."""
    x = np.asarray(x, float)
    s = np.where(x < m, (x - a) / (m - a), (b - x) / (b - m)) if a < b else morro(-x, -a, -m, -b)
    s = np.clip(s, 0, 1)
    return s * s * (3 - 2 * s) if a < b else s


# Centro do tronco em cada altura: a fita cresce para longe dele.
alturas_c = np.arange(Y_QUADRIL - 25, Y_PESC + 1, 1.0)
centro_z = []
for y in alturas_c:
    a, t = fatia(V, np.array([0, y, 0]), cima, "tronco")
    z = V[a[:, 0], 2] + t * (V[a[:, 1], 2] - V[a[:, 0], 2])
    centro_z.append((z.min() + z.max()) / 2)
cz = np.interp(V[:, 1], alturas_c, centro_z)
radial = np.stack([V[:, 0], np.zeros(len(V)), V[:, 2] - cz], 1)
no_tronco = 1 - np.clip(braco + braco_r, 0, 1)

LOCAL = {}
faixas = {
    "pescoco": (y_pescoco - 3.5, Y_PESC, y_cabeca - 1.5),
    "ombros": (Y_PEITO, Y_OMBROS, y_pescoco + 1.5),
    "peito": (Y_CINTURA, Y_PEITO, Y_OMBROS + 2),
    "cintura": (Y_ABDOMEN, Y_CINTURA, Y_PEITO),
    "abdomen": (Y_QUADRIL, Y_ABDOMEN, Y_CINTURA),
    "quadril": (Y_QUADRIL - 17, Y_QUADRIL, Y_ABDOMEN),
}
# Quanto cada braço, inteiro, se afasta quando o tronco cresce atrás dele.
empurra = {"ombros": 1.0, "peito": 0.55}
for n, (a, m, b) in faixas.items():
    d = morro(V[:, 1], a, m, b)[:, None] * radial * no_tronco[:, None]
    if n in empurra:
        x = abs(ponto("l-shoulder", "l-braco")[0]) * empurra[n]
        d[:, 0] += x * (np.clip(braco, 0, 1) - np.clip(braco_r, 0, 1))
    LOCAL[n] = d
for n, (a, b, f) in EIXOS.items():
    eixo = b - a
    comp = np.linalg.norm(eixo)
    u = eixo / comp
    s = (V - a) @ u / comp
    l = "l" if n.endswith("_e") else "r"
    if n.startswith(("braco", "antebraco")):
        fora = morro(braco if l == "l" else braco_r, 0.35, 0.85, 1e3)
        limites = (0.02, f, 1.02) if n.startswith("braco") else (-0.12, f, 1.0)
    else:
        fora = np.clip((V[:, 0] if l == "l" else -V[:, 0]) / 2.5, 0, 1) * no_tronco
        limites = (-0.02, f, 1.0) if n.startswith("coxa") else (-0.02, f, 0.95)
    # Uma curva no lugar do eixo reto: o centro da perna e do braço não fica na linha das juntas.
    dentro = (fora > 0.9) & (s > limites[0]) & (s < limites[2])
    c = np.stack([np.polyval(np.polyfit(s[dentro], V[dentro][:, k], 3), np.clip(s, *limites[::2])) for k in range(3)], 1)
    r = V - c
    r -= (r @ u)[:, None] * u
    LOCAL[n] = morro(s, *limites)[:, None] * r * fora[:, None]

for d in LOCAL.values():
    d[~e_pele] = 0

# Respirar: peito abre e sobe um pouco, ombros e cabeça acompanham.
sobe = 1 / (1 + np.exp(-(V[:, 1] - (Y_PEITO - 6)) / 4))
RESPIRO = LOCAL["peito"] * 0.016 + morro(V[:, 1], Y_CINTURA - 4, Y_PEITO - 4, Y_OMBROS)[:, None] * radial * no_tronco[:, None] * [0, 0, 0.022]
RESPIRO[:, 1] += 0.35 * sobe

# ---------- tabela de músculo x gordura ----------

GRADE = np.linspace(-1, 1, 9)


def macro(m, g):
    return V + abs(m) * MACRO["musculo+" if m >= 0 else "musculo-"] + abs(g) * MACRO["gordura+" if g >= 0 else "gordura-"]


def volume_litros(v):
    a, b, c = v[TRIS[:, 0]], v[TRIS[:, 1]], v[TRIS[:, 2]]
    return np.einsum("ij,ij->i", a, np.cross(b, c)).sum() / 6 / 1000


tabela = [[volume_litros(macro(m, g))] + [contorno(macro(m, g), ANEIS[n]) for n in ANEIS] for m in GRADE for g in GRADE]

# ---------- arquivo ----------
# "NXC1", tamanho do cabeçalho, cabeçalho JSON, blocos binários na ordem do cabeçalho.
# O arquivo inteiro vai comprimido (gzip) e o navegador descomprime.

blocos, deslocamento = [], 0


def bloco(arr, tipo):
    global deslocamento
    b = np.asarray(arr).astype(tipo).tobytes()
    b += b"\0" * (-len(b) % 4)
    blocos.append(b)
    inicio = deslocamento
    deslocamento += len(b)
    return inicio


def variacao(d):
    q = np.round(d / PASSO_DELTA)
    idx = np.nonzero(np.abs(q).max(1) >= 1)[0]
    return {"n": len(idx), "indices": bloco(idx, "<u2"), "deltas": bloco(q[idx].T, "<i2")}


# Bermuda: aqui vai só quem é perna ou quadril (a mão passa na mesma altura); a barra reta
# quem corta é o app. 0 = pele, 1 = pele que pode ser bermuda, 2 = rosto, 3 = tênis, 4 = olhos, 5 = cabelo.
bermuda = (P["l-coxa"] + P["r-coxa"] + P["tronco"] + P["l-canela"] + P["r-canela"]) > 0.5
PARTES[(PARTES == 0) & bermuda] = 1

cab = {
    "altura": round(float(ALTURA), 3), "vertices": len(V), "triangulos": len(TRIS), "bermuda_de": round(float(y_virilha - 19), 2), "bermuda_ate": round(float(Y_ABDOMEN - 3), 2), "passo_base": PASSO_BASE, "passo_delta": PASSO_DELTA,
    "posicoes": bloco(np.round((V - [0, 100, 0]) / PASSO_BASE).T, "<i2"), "faces": bloco(TRIS, "<u2"), "partes": bloco(PARTES, "u1"),
    "uv": bloco(np.round(UV / PASSO_UV).T, "<i2"), "passo_uv": PASSO_UV, "relevo_cm": RELEVO_CM,
    "gemeos": {"n": len(GEMEOS), "pares": bloco(GEMEOS, "<u2")},
    "macro": {n: variacao(d) for n, d in MACRO.items()},
    "local": {n: variacao(d) for n, d in LOCAL.items()},
    "respiro": variacao(RESPIRO * 10), "balanco": variacao(BALANCO),
    "aneis": {n: {"n": len(t), "arestas": bloco(a, "<u2"), "t": bloco(t, "<f4")} for n, (a, t) in ANEIS.items()},
    "grade": [round(float(x), 4) for x in GRADE], "tabela": bloco(np.array(tabela), "<f4"),
}
texto = json.dumps(cab, separators=(",", ":")).encode()
texto += b" " * (-len(texto) % 4)
bruto = b"NXC1" + struct.pack("<I", len(texto)) + texto + b"".join(blocos)
SAIDA.mkdir(parents=True, exist_ok=True)
(SAIDA / "corpo.bin").write_bytes(gzip.compress(bruto, 9, mtime=0))
print(f"{len(V)} vértices, {len(TRIS)} triângulos, {len(bruto) / 1e6:.2f} MB, comprimido {(SAIDA / 'corpo.bin').stat().st_size / 1e6:.2f} MB")
for n, a in ANEIS.items():
    print(f"  {n:14s} {contorno(V, a):6.1f} cm  {len(a[1])} pontos")
print(f"  volume {volume_litros(V):.1f} L, altura {ALTURA:.1f} cm")

# ---------- relevo dos músculos ----------
# Desenhado no corpo de braços abertos (antes da pose), para o braço não encostar no tronco.

corpo_neutro = NEUTRO[usados]
peso_braco = (braco + braco_r)[:N_PELE]
alturas_t = np.arange(-12, 80, 1.0)
medidas_t = []
for y in alturas_t:
    f = corpo_neutro[(peso_braco < 0.3) & (np.abs(corpo_neutro[:, 1] - max(y, 3)) < 1.5)]
    if y > j_neck[1] + 1.5:
        f = f[f[:, 2] < 9.5]  # o queixo não é pescoço
    if len(f) < 4:
        medidas_t.append(medidas_t[-1])
        continue
    medidas_t.append((np.abs(f[:, 0]).max(), np.ptp(f[:, 2]) / 2, (f[:, 2].max() + f[:, 2].min()) / 2))
medidas_t = np.array(medidas_t)


def medidas_tronco(y):
    return [np.interp(y, alturas_t, medidas_t[:, k]) for k in range(3)]


juntas = {
    nome: junta(f"l-{j}") * DM
    for nome, j in (("ombro", "shoulder"), ("cotovelo", "elbow"), ("punho", "hand"), ("quadril", "upper-leg"), ("joelho", "knee"), ("tornozelo", "ankle"))
}
no_mapa = np.array([t for t in tris if (np.array(t) < N_PELE).all() and (PARTES[list(t)] <= 1).all() and (UV[list(t)] > 0).all()])
imagem = musculos.assar(
    no_mapa, UV[no_mapa], np.concatenate([corpo_neutro, peso_braco[:, None]], 1),
    lambda p: musculos.relevo(p[:, :3], p[:, 3], medidas_tronco, juntas), *RELEVO,
)
# A linha de baixo da imagem é o v = 0 do mapa, como o three.js espera.
Image.fromarray(np.round(np.clip(imagem / RELEVO_CM, 0, 1) * 255).astype(np.uint8)[::-1]).save(SAIDA / "relevo.webp", lossless=True, method=6)
print(f"  relevo {(SAIDA / 'relevo.webp').stat().st_size / 1e3:.0f} KB")
