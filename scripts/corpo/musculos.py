"""O relevo dos músculos do boneco: um desenho por parte do corpo, assado numa imagem.

A malha do MakeHuman é lisa demais para mostrar músculo (um vértice a cada 1,2 cm). Aqui cada
músculo é um polígono desenhado sobre a parte do corpo "desenrolada":

  tronco  (ângulo em volta do tronco, altura em cm)   0 = frente, 90 = lado, 180 = costas
  braço   (ângulo em volta do osso, posição)          0 = ombro, 1 = cotovelo, 2 = punho
  perna   (ângulo em volta do osso, posição)          0 = quadril, 1 = joelho, 2 = tornozelo

Cada polígono vira uma almofada; onde duas se encontram fica o sulco. Só o lado esquerdo é
desenhado, o direito é o espelho.
"""

import numpy as np

# nome: (altura da almofada, largura da borda em cm, pontos)
TRONCO = {
    "peitoral": (1.0, 2.2, [(4, 57.5), (20, 59), (42, 59.5), (68, 58), (84, 54), (74, 49), (58, 45.2), (40, 42.8), (22, 42.4), (8, 43.6), (4, 48)]),
    "abdome 1": (0.7, 1.1, [(3, 41), (14, 41.2), (23, 38.5), (27, 35.8), (15, 35.2), (3, 35.6)]),
    "abdome 2": (0.7, 1.1, [(3, 34.6), (15, 34.2), (28, 34.8), (29, 29.6), (16, 28.8), (3, 29.2)]),
    "abdome 3": (0.65, 1.1, [(3, 28.2), (16, 27.8), (29, 28.6), (28, 23.2), (16, 22.4), (3, 22.8)]),
    "abdome 4": (0.5, 1.6, [(3, 21.8), (16, 21.4), (27, 22.2), (24, 15), (14, 8.5), (3, 6)]),
    "serrátil 1": (0.5, 0.8, [(64, 45.5), (80, 47), (92, 45), (78, 42.5), (62, 42)]),
    "serrátil 2": (0.5, 0.8, [(54, 41.4), (76, 41.8), (92, 41.5), (76, 38.4), (54, 37.6)]),
    "serrátil 3": (0.45, 0.8, [(46, 37), (72, 37.6), (90, 37.5), (72, 34.6), (46, 33.4)]),
    "oblíquo": (0.6, 1.8, [(34, 32.6), (60, 33.4), (92, 35.5), (118, 30), (124, 23), (100, 20.4), (74, 19), (50, 14.5), (32, 11), (31, 20)]),
    "dorsal": (0.95, 2.4, [(86, 52), (94, 44), (98, 37), (118, 32), (140, 26), (164, 19), (175, 22), (174, 33), (163, 40), (150, 45), (126, 47.4), (106, 51)]),
    "trapézio": (0.9, 1.8, [(177, 71), (158, 71), (138, 66), (106, 62.6), (112, 59.5), (138, 57), (157, 50), (168, 41), (177, 32.5)]),
    "trapézio alto": (0.6, 1.4, [(66, 61.4), (92, 63), (110, 67), (124, 71), (108, 72), (88, 68), (66, 64)]),
    "infraespinal": (0.8, 1.5, [(154, 49.6), (137, 55.4), (114, 57.4), (103, 55), (108, 52.4), (128, 48.8), (150, 46.4)]),
    "lombar": (0.7, 1.3, [(176, 31), (166, 32), (158, 25), (160, 17), (170, 13.5), (176, 14)]),
    "glúteo": (1.0, 3.0, [(176, 11), (160, 15.5), (136, 14.5), (112, 8), (106, 0), (120, -5), (150, -6.5), (174, -2)]),
    "glúteo médio": (0.6, 2.0, [(144, 17.5), (118, 19), (92, 17.5), (80, 10), (92, 2), (104, 8), (126, 14.5)]),
    "pescoço": (0.6, 0.9, [(5, 60.5), (20, 60.8), (62, 68), (98, 76), (76, 77), (42, 70), (14, 64)]),
}
BRACO = {
    "deltoide da frente": (0.9, 1.3, [(-38, 0.08), (0, -0.12), (42, -0.28), (52, 0.05), (66, 0.38), (72, 0.54), (48, 0.44), (10, 0.3), (-22, 0.2)]),
    "deltoide do lado": (0.9, 1.3, [(47, -0.3), (118, -0.3), (112, 0.06), (92, 0.36), (77, 0.56), (68, 0.36), (56, 0.05)]),
    "deltoide de trás": (0.9, 1.3, [(123, -0.3), (175, -0.12), (200, 0.08), (168, 0.26), (120, 0.42), (82, 0.55), (97, 0.36), (117, 0.06)]),
    "bíceps": (1.0, 1.4, [(-58, 0.36), (-18, 0.3), (30, 0.42), (50, 0.58), (42, 0.8), (14, 0.96), (-16, 0.96), (-48, 0.82), (-64, 0.6)]),
    "braquial": (0.6, 0.9, [(58, 0.58), (80, 0.58), (78, 0.8), (54, 0.93), (46, 0.84)]),
    "tríceps de fora": (0.95, 1.3, [(90, 0.54), (128, 0.42), (168, 0.32), (172, 0.6), (150, 0.76), (112, 0.8), (88, 0.72)]),
    "tríceps de dentro": (0.95, 1.4, [(177, 0.28), (212, 0.2), (262, 0.34), (276, 0.58), (250, 0.8), (208, 0.84), (180, 0.64)]),
    "tendão do tríceps": (0.3, 0.8, [(158, 0.8), (178, 0.7), (204, 0.88), (190, 1.0), (165, 1.0)]),
    "braquiorradial": (0.8, 1.2, [(58, 0.88), (92, 0.86), (96, 1.02), (68, 1.28), (40, 1.62), (24, 1.6), (22, 1.25), (30, 1.02)]),
    "flexores": (0.8, 1.3, [(14, 1.12), (16, 1.5), (0, 1.8), (-34, 1.82), (-80, 1.6), (-104, 1.25), (-78, 1.04), (-28, 1.03)]),
    "extensores": (0.8, 1.2, [(102, 0.98), (140, 1.0), (158, 1.2), (140, 1.55), (108, 1.82), (72, 1.7), (52, 1.6), (78, 1.28)]),
    "ulnar": (0.65, 1.1, [(168, 1.06), (212, 1.06), (244, 1.2), (246, 1.5), (212, 1.78), (150, 1.72), (152, 1.5), (170, 1.2)]),
}
PERNA = {
    "reto femoral": (0.9, 1.8, [(-8, 0.06), (18, 0.06), (30, 0.3), (24, 0.58), (12, 0.8), (-2, 0.82), (-16, 0.6), (-24, 0.3)]),
    "vasto de fora": (0.95, 1.8, [(28, 0.1), (64, 0.12), (92, 0.35), (92, 0.62), (66, 0.86), (30, 0.92), (17, 0.86), (28, 0.6), (35, 0.32)]),
    "vasto de dentro": (1.1, 1.6, [(-22, 0.52), (-8, 0.82), (-8, 0.92), (-34, 0.98), (-66, 0.9), (-76, 0.74), (-52, 0.56)]),
    "adutores": (0.75, 2.0, [(-14, 0.05), (-30, 0.32), (-32, 0.48), (-60, 0.54), (-86, 0.72), (-112, 0.6), (-118, 0.25), (-90, 0.1), (-50, 0.02)]),
    "posterior de fora": (0.9, 1.7, [(176, 0.2), (140, 0.18), (104, 0.24), (100, 0.6), (106, 0.9), (124, 0.99), (148, 0.86), (175, 0.62)]),
    "posterior de dentro": (0.9, 1.7, [(181, 0.2), (222, 0.2), (238, 0.35), (246, 0.65), (258, 0.9), (236, 0.99), (206, 0.86), (182, 0.62)]),
    "patela": (0.7, 1.0, [(-20, 0.98), (0, 0.94), (20, 0.98), (18, 1.06), (0, 1.1), (-18, 1.06)]),
    "gêmeo de fora": (1.1, 1.5, [(177, 1.05), (150, 0.99), (116, 1.06), (100, 1.2), (108, 1.38), (140, 1.47), (168, 1.46), (177, 1.38)]),
    "gêmeo de dentro": (1.1, 1.5, [(182, 1.05), (212, 0.99), (246, 1.06), (268, 1.2), (264, 1.38), (234, 1.52), (200, 1.53), (182, 1.4)]),
    "sóleo de fora": (0.6, 1.2, [(96, 1.32), (108, 1.44), (142, 1.52), (168, 1.52), (162, 1.76), (120, 1.72), (94, 1.5)]),
    "sóleo de dentro": (0.6, 1.2, [(274, 1.32), (264, 1.45), (232, 1.57), (196, 1.58), (198, 1.76), (240, 1.72), (270, 1.52)]),
    "tibial": (0.8, 1.2, [(6, 1.1), (34, 1.08), (50, 1.22), (42, 1.5), (16, 1.82), (-2, 1.84), (6, 1.5)]),
    "fibular": (0.6, 1.0, [(58, 1.08), (92, 1.1), (93, 1.3), (88, 1.55), (74, 1.8), (46, 1.7), (52, 1.45), (58, 1.25)]),
}


def suavizar(pts, por_lado=8):
    """Curva fechada que passa pelos pontos (Catmull-Rom)."""
    p = np.asarray(pts, float)
    a, b, c, d = np.roll(p, 1, 0), p, np.roll(p, -1, 0), np.roll(p, -2, 0)
    t = (np.arange(por_lado) / por_lado)[None, :, None]
    a, b, c, d = (x[:, None] for x in (a, b, c, d))
    return (0.5 * (2 * b + (c - a) * t + (2 * a - 5 * b + 4 * c - d) * t**2 + (3 * b - a - 3 * c + d) * t**3)).reshape(-1, 2)


def dentro(q, poli):
    """Distância de cada ponto até a borda do polígono; zero do lado de fora."""
    saida = np.zeros(len(q))
    perto = np.nonzero(((q > poli.min(0)) & (q < poli.max(0))).all(1))[0]
    x, y = q[perto].T
    menor, impar = np.full(len(perto), np.inf), np.zeros(len(perto), bool)
    for (ax, ay), (bx, by) in zip(poli, np.roll(poli, -1, 0)):
        dx, dy = bx - ax, by - ay
        t = np.clip(((x - ax) * dx + (y - ay) * dy) / (dx * dx + dy * dy + 1e-12), 0, 1)
        menor = np.minimum(menor, (x - ax - t * dx) ** 2 + (y - ay - t * dy) ** 2)
        corta = (ay > y) != (by > y)
        impar ^= corta & (x < ax + (y - ay) * dx / (dy if dy else 1))
    saida[perto] = np.where(impar, np.sqrt(menor), 0)
    return saida


def almofadas(musculos, angulo, pos, cm_grau, cm_pos):
    """Altura do relevo: o músculo mais alto em cada ponto. cm_* dão a distância em cm."""
    h = np.zeros(len(angulo))
    for alto, borda, pts in musculos.values():
        poli = suavizar(pts) * [cm_grau, cm_pos]
        for volta in (-360, 0, 360):
            d = dentro(np.stack([(angulo + volta) * cm_grau, pos * cm_pos], 1), poli)
            u = np.clip(d / (2.2 * borda), 0, 1)
            h = np.maximum(h, alto * np.sqrt(1 - (1 - u) ** 2))
    return h


def relevo(p, peso_braco, medidas_tronco, juntas):
    """Relevo em cada ponto p (corpo em pé, braços abertos, em cm).

    medidas_tronco(y) devolve meia largura, meia profundidade e centro (z) do tronco."""
    q = np.stack([np.abs(p[:, 0]), p[:, 1], p[:, 2]], 1)

    larg, prof, meio = medidas_tronco(q[:, 1])
    ang = np.degrees(np.arctan2(q[:, 0] / larg, (q[:, 2] - meio) / prof))
    tronco = almofadas(TRONCO, ang, q[:, 1], 0.21, 1.0)

    def membro(musculos, a, b, c, fora, cm_grau):
        """a, b, c: as três juntas. fora: para que lado aponta o ângulo 90."""
        def trecho(i, f):
            eixo = f - i
            comp = np.linalg.norm(eixo)
            u = eixo / comp
            frente = np.array([0, 0, 1.0]) - u[2] * u
            frente /= np.linalg.norm(frente)
            lado = np.cross(u, frente)
            lado *= np.sign(lado @ fora)
            return (q - i) @ u / comp, (q - i) @ frente, (q - i) @ lado, comp

        s1, f1, l1, c1 = trecho(a, b)
        s2, f2, l2, _ = trecho(b, c)
        k = np.clip((s1 - 0.8) / 0.4, 0, 1)  # perto da junta do meio, um trecho vira o outro
        k = k * k * (3 - 2 * k)
        ang = np.degrees(np.arctan2(l1 * (1 - k) + l2 * k, f1 * (1 - k) + f2 * k))
        return almofadas(musculos, ang, s1 * (1 - k) + (1 + s2) * k, cm_grau, c1), s1

    braco, _ = membro(BRACO, juntas["ombro"], juntas["cotovelo"], juntas["punho"], np.array([0.7, 0.7, 0]), 0.085)
    perna, s = membro(PERNA, juntas["quadril"], juntas["joelho"], juntas["tornozelo"], np.array([1.0, 0, 0]), 0.125)
    h = np.maximum(tronco, perna * np.clip((s - 0.02) / 0.1, 0, 1))
    k = np.clip((peso_braco - 0.25) / 0.5, 0, 1)
    return h * (1 - k) + braco * k


def assar(tris, uv, vertices, calcular, largura, altura):
    """Desenha em (largura x altura) o valor de calcular(pontos), seguindo o mapa uv (0 a 1).

    vertices: o que interpolar em cada vértice (posição, peso...)."""
    dono = -np.ones((altura, largura), int)
    bari = np.zeros((altura, largura, 3))
    t = uv * [largura, altura] - 0.5
    for i, (a, b, c) in enumerate(t):
        x0, y0 = np.maximum(np.floor(np.minimum(np.minimum(a, b), c)).astype(int), 0)
        x1, y1 = np.ceil(np.maximum(np.maximum(a, b), c)).astype(int) + 1
        area = (b[0] - a[0]) * (c[1] - a[1]) - (b[1] - a[1]) * (c[0] - a[0])
        if abs(area) < 1e-9:
            continue
        x, y = np.meshgrid(np.arange(x0, min(x1, largura)), np.arange(y0, min(y1, altura)))
        v = ((x - a[0]) * (c[1] - a[1]) - (y - a[1]) * (c[0] - a[0])) / area
        w = ((b[0] - a[0]) * (y - a[1]) - (b[1] - a[1]) * (x - a[0])) / area
        ok = (v >= -1e-3) & (w >= -1e-3) & (v + w <= 1.001)
        dono[y[ok], x[ok]] = i
        bari[y[ok], x[ok]] = np.stack([1 - v - w, v, w], -1)[ok]
    cheio = dono >= 0
    pontos = np.einsum("nk,nkd->nd", bari[cheio], vertices[tris[dono[cheio]]])
    im = np.zeros((altura, largura))
    im[cheio] = calcular(pontos)

    def vizinhos(x):
        x = np.pad(x, 1, mode="edge")
        return sum(x[1 + i : x.shape[0] - 1 + i, 1 + j : x.shape[1] - 1 + j] for i in (-1, 0, 1) for j in (-1, 0, 1))

    # Alarga a borda para fora do mapa: sem isto, a costura apareceria como um risco.
    feito = cheio.astype(float)
    for _ in range(10):
        n = vizinhos(feito)
        im = np.where(feito > 0, im, vizinhos(im * feito) / np.maximum(n, 1))
        feito = np.maximum(feito, n > 0)
    for _ in range(4):
        im = vizinhos(im) / 9
    return im
