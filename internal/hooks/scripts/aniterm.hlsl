// aniterm particles: a Windows Terminal pixel shader.
// Written by `aniterm particles on`. Local edits are overwritten.
//
// A shader is not told where the cursor is, so the PowerShell hook paints eight
// cells at the top right while an effect runs, left to right:
//   data7 data6 data5 data4 data3 data2 data1 MAGIC
//   data1 = event + 16 * motion, progress, first row
//      data2 = first column, length (12 bits each)
//   data3 = window width, old column       data4, data5 = the two effect colors
//   data6, data7 = progress of the six letters typed before the newest one
// For "move", length holds the old row. With no MAGIC cell the screen is untouched.

Texture2D shaderTexture;
SamplerState samplerState;

cbuffer PixelShaderSettings {
    float  Time;
    float  Scale;
    float2 Resolution;
    float4 Background;
};

static const float3 MAGIC = float3(1.0, 254.0, 3.0) / 255.0;

#define REVEAL 1
#define BURST  2
#define SUBMIT 3
#define MOVE   4
#define SELECT 5
#define TYPE   6

float4 load(float2 p) { return shaderTexture.Load(int3(p, 0)); }

bool isMagic(float2 p) { return all(abs(load(p).rgb - MAGIC) < 1.5 / 255.0); }

bool findMarker(out float2 origin, out float2 cell) {
    origin = 0;
    cell = 0;
    float2 hit = -1;
    float rows[3] = { 12.0, 20.0, 30.0 };
    [loop] for (int j = 0; j < 3; j++) {
        [loop] for (int i = 0; i < 24; i++) {
            float2 p = float2(Resolution.x - 1 - i * 2 * Scale, rows[j] * Scale);
            if (isMagic(p)) { hit = floor(p); break; }
        }
        if (hit.x >= 0) break;
    }
    if (hit.x < 0) return false;
    float2 lo = hit, hi = hit;
    [loop] for (int a = 0; a < 64; a++)  { if (!isMagic(float2(lo.x - 1, hit.y))) break; lo.x--; }
    [loop] for (int b = 0; b < 64; b++)  { if (!isMagic(float2(hi.x + 1, hit.y))) break; hi.x++; }
    [loop] for (int c = 0; c < 128; c++) { if (!isMagic(float2(hit.x, lo.y - 1))) break; lo.y--; }
    [loop] for (int d = 0; d < 128; d++) { if (!isMagic(float2(hit.x, hi.y + 1))) break; hi.y++; }
    origin = lo;
    cell = hi - lo + 1;
    return cell.x > 3 && cell.y > 6;
}

float hash(float2 p, float n) { return frac(sin(dot(p, float2(12.9898, 78.233)) + n * 37.719) * 43758.5453); }
float easeOut(float t)   { return 1.0 - pow(1.0 - t, 3.0); }
float easeInOut(float t) { return t < 0.5 ? 4.0 * t * t * t : 1.0 - pow(-2.0 * t + 2.0, 3.0) / 2.0; }
float glow(float d, float s) { return exp(-(d * d) / (s * s)); }

// Light over a premultiplied pixel, so it also shows on a see-through background.
float4 lit(float4 base, float3 color, float a) {
    a = saturate(a);
    return float4(base.rgb * (1 - a) + color * a, base.a + (1 - base.a) * a);
}

struct Range { float2 grid, cell; float col, row, len, width; };

// Position of cell c within the affected text, or -1.
float indexOf(Range r, float2 c) {
    if (c.x < 0 || c.x >= r.width) return -1;
    float i = (c.y - r.row) * r.width + c.x - r.col;
    return (i >= 0 && i < r.len) ? i : -1;
}

float inkOf(float4 t, float4 bg) {
    return saturate((length(t.rgb - bg.rgb) + abs(t.a - bg.a) * 0.5 - 0.06) * 3.0);
}

// True when p is too far from the affected text for any effect to reach it.
bool farFrom(float2 p, Range r, float2 pad) {
    float lastRow = r.row + floor((r.col + r.len - 1) / r.width);
    float2 lo = r.grid + float2(lastRow > r.row ? 0 : r.col, r.row) * r.cell;
    float2 hi = r.grid + float2(lastRow > r.row ? r.width : r.col + r.len, lastRow + 1) * r.cell;
    return any(p < lo - pad) || any(p > hi + pad);
}

// How each style moves a letter. `aniterm particles hook` sends these numbers.
#define BLUR       1
#define SPRING     2
#define TRACKING   3
#define GLITCH     4
#define BLINK      5
#define PARTICLES  6
#define SEQUENCE   7
#define ACCELERATE 8
#define DISSOLVE   9

// Progress of letter i: 0 is gone, 1 is sharp and still. Text arrives left to right
// and leaves right to left.
float progressOf(int event, int motion, float i, float len, float t, float3 e1, float3 e2) {
    if (event == TYPE) {
        int k = (int)(len - 1 - i);  // letters typed after this one
        if (k <= 0) return t;
        if (k <= 3) return e1[k - 1];
        return k <= 6 ? e2[k - 4] : 1.0;
    }
    bool leaving = event == BURST || event == SUBMIT;
    float order = len > 1 ? i / (len - 1) : 0;
    if (leaving && len > 1) order = 1 - order;
    if (motion == ACCELERATE) order = sqrt(order);
    float stagger = len > 1 ? (motion == SEQUENCE || motion == ACCELERATE ? 0.85 : 0.55) : 0;
    // A submitted command comes back at the end, so it leaves a little sooner.
    float done = saturate(((event == SUBMIT ? t / 0.8 : t) - order * stagger) / (1 - stagger));
    return leaving ? 1 - done : done;
}

// Each letter that is not at rest is lifted out of its cell, moved, and blurred like
// CSS filter: blur(), in its own color. At rest it is exactly what the terminal drew.
float4 letters(float4 color, float4 bg, float2 p, Range r, int event, int motion, float t, float3 e1, float3 e2) {
    float2 c = floor((p - r.grid) / r.cell);
    float4 result = color;
    float own = indexOf(r, c);
    if (own >= 0 && progressOf(event, motion, own, r.len, t, e1, e2) < 1) result = bg;

    // Moved and blurred letters spill into the cells around them.
    [loop] for (int dy = -1; dy <= 1; dy++) {
        [loop] for (int dx = -2; dx <= 2; dx++) {
            float2 cc = c + float2(dx, dy);
            float i = indexOf(r, cc);
            if (i < 0) continue;
            float progress = progressOf(event, motion, i, r.len, t, e1, e2);
            if (progress >= 1 || progress <= 0) continue;

            float soft = 1 - easeOut(progress);
            float alpha = saturate(progress * 2.5);
            float2 scale = 1, offset = 0;
            float radius = 0, split = 0;
            if (motion == SPRING) {
                float s = progress - 1;
                float back = 1 + 4 * s * s * s + 3 * s * s;  // overshoots, then settles
                scale = 0.3 + 0.7 * back;
                offset.y = (1 - back) * r.cell.y * 0.5;
                radius = soft * 1.5 * Scale;
            } else if (motion == TRACKING) {
                offset.x = soft * r.cell.x * 1.4;
                radius = soft * 3 * Scale;
            } else if (motion == GLITCH) {
                float left = 1 - progress;
                offset.x = (hash(float2(cc.x, floor(progress * 12)), 1) - 0.5) * r.cell.x * left * 1.2;
                split = left * r.cell.x * 0.35;
                radius = left * 1.2 * Scale;
            } else if (motion == BLINK) {
                alpha = 0.5 - 0.5 * cos(progress * 9.42478);
            } else if (motion == SEQUENCE || motion == ACCELERATE) {
                radius = soft * 2 * Scale;
                offset.y = soft * r.cell.y * 0.12;
            } else if (motion == DISSOLVE) {
                radius = soft * 7 * Scale;
                scale = 1 + soft * 0.4;
                offset.y = -soft * r.cell.y * 0.55;
            } else {  // BLUR
                radius = soft * 6 * Scale;
                scale = 1 + soft * 0.25;
                offset.y = soft * r.cell.y * 0.2;
            }

            float2 center = r.grid + (cc + 0.5) * r.cell;
            float2 q = center + (p - center - offset) / scale;
            float2 extent = r.cell * 0.5;
            if (any(abs(q - center) > extent + radius * 1.4 + split + 1)) continue;

            // A golden-angle spiral: even coverage without the stripes a square grid leaves.
            int taps = radius > 0.25 ? 96 : 1;
            float total = 0;
            float4 sum = 0;
            [loop] for (int k = 0; k < taps; k++) {
                float ring = taps > 1 ? sqrt((k + 0.5) / 96.0) : 0;
                float turn = k * 2.399963;
                float g = exp(-ring * ring * 2.5);
                total += g;
                float2 at = q + float2(cos(turn), sin(turn)) * ring * radius * 1.4;
                float2 inside = saturate(extent - abs(at - center) + 0.5);  // only this letter
                float4 ink = shaderTexture.SampleLevel(samplerState, at / Resolution, 0) - bg;
                if (split > 0) {
                    ink.r = shaderTexture.SampleLevel(samplerState, (at - float2(split, 0)) / Resolution, 0).r - bg.r;
                    ink.b = shaderTexture.SampleLevel(samplerState, (at + float2(split, 0)) / Resolution, 0).b - bg.b;
                }
                sum += ink * (g * inside.x * inside.y);
            }
            // Blur spreads the ink thin; a little gain keeps the shape readable.
            result = saturate(result + sum / total * alpha * (1 + saturate(radius / (6 * Scale)) * 0.8));
        }
    }
    return result;
}

// The text is cut into tiny tiles that leave right to left, like Aceternity's vanishing input.
float4 particles(float4 color, float4 bg, float2 p, Range r, float t) {
    float size = max(2.0, floor(2.0 * Scale));
    float2 offMin = float2(-7, -18);
    float2 offMax = float2(15, 6);
    float reachOf = size * 2.5;  // how far a particle's halo spreads

    float4 result = indexOf(r, floor((p - r.grid) / r.cell)) >= 0 ? bg : color;
    float3 light = 0;
    float weight = 0;

    // Only tiles whose offset could land them on this pixel.
    float2 first = floor((p - offMax * size - reachOf) / size);
    float2 last = floor((p - offMin * size + reachOf) / size);
    [loop] for (float y = first.y; y <= last.y; y++) {
        [loop] for (float x = first.x; x <= last.x; x++) {
            float2 tile = float2(x, y);
            float2 center = (tile + 0.5) * size;
            float i = indexOf(r, floor((center - r.grid) / r.cell));
            if (i < 0) continue;

            float along = r.len > 1 ? i / (r.len - 1) : 0;
            float h1 = hash(tile, 1), h2 = hash(tile, 2), h3 = hash(tile, 3);
            float local = saturate((t - (1 - along) * 0.45 - h3 * 0.1) / 0.45);
            float fly = easeOut(local);

            float2 off = lerp(offMin, offMax, float2(h1, h2)) * size * fly;
            float2 d = p - off - center;

            if (fly < 0.01) {  // not yet swept: the glyph's own pixels, exactly
                if (all(d >= -size * 0.5) && all(d < size * 0.5)) {
                    float4 own = load(center + d);
                    if (inkOf(own, bg) > 0) result = own;
                }
                continue;
            }

            // In flight: a round soft dot, in the letter's color, wherever the tile held ink.
            float dist = length(d);
            if (dist > reachOf) continue;
            float4 a0 = load(center - size * 0.25), a1 = load(center + size * 0.25);
            float4 a2 = load(center + float2(size, -size) * 0.25), a3 = load(center + float2(-size, size) * 0.25);
            float ink0 = max(inkOf(a0, bg), inkOf(a1, bg)), ink1 = max(inkOf(a2, bg), inkOf(a3, bg));
            float ink = saturate(max(ink0, ink1) * 1.5);
            if (ink <= 0) continue;

            float radius = size * (0.8 + 0.5 * h2) * (1 - 0.3 * saturate(fly));
            float alpha = ink * glow(dist, radius) * 0.8 * (1 - local * local);  // soft edges, no specks
            float4 own = inkOf(a0, bg) > inkOf(a1, bg) ? a0 : a1;
            light += own.rgb / max(own.a, 0.01) * alpha;
            weight += alpha;
        }
    }
    if (weight > 0) result = lit(result, light / weight, weight);
    return result;
}

// The cursor stretches toward its new cell, then the tail catches up.
float4 smear(float4 color, float4 bg, float2 p, float2 from, float2 to, float2 cell, float t, float3 colorA, float3 colorB) {
    float2 head = lerp(from, to, easeOut(saturate(t * 1.7)));
    float2 tail = lerp(from, to, easeInOut(t));
    float2 squash = float2(1.0, cell.x / cell.y * 1.15);
    float2 pa = (p - tail) * squash, ba = (head - tail) * squash;
    float k = saturate(dot(pa, ba) / max(dot(ba, ba), 0.001));
    float dist = length(pa - ba * k) - cell.x * 0.5 * lerp(0.25, 1.0, k);
    float fade = 1 - t * t;
    float3 hue = lerp(colorB, colorA, k);
    color = lit(color, hue, saturate(0.5 - dist) * fade * 0.5 * (1 - inkOf(color, bg)));
    color = lit(color, hue, glow(max(dist, 0), cell.x * 0.9) * fade * 0.22 * (1 - inkOf(color, bg) * 0.8) * lerp(0.3, 1.0, k));
    [unroll] for (int i = 0; i < 10; i++) {
        float2 seed = float2(i, to.x);
        float along = hash(seed, 1);
        float age = saturate((t - along * 0.5) / 0.5);
        float2 q = lerp(from, to, along) + (float2(hash(seed, 2), hash(seed, 3)) - 0.5) * cell * float2(1.0, 1.2) * (0.4 + age);
        color = lit(color, hue, glow(length(p - q), 1.4 * Scale) * sin(age * 3.14159) * step(1.0, length(to - from) / cell.x - 1));
    }
    return color;
}

float4 main(float4 pos : SV_POSITION, float2 tex : TEXCOORD) : SV_TARGET {
    float4 color = shaderTexture.Sample(samplerState, tex);
    float2 origin, cell;
    if (!findMarker(origin, cell)) return color;

    float2 p = pos.xy;
    float4 bg = load(float2(1, 1));  // window padding: the background as drawn
    if (p.x >= origin.x - cell.x * 7 && p.x < origin.x + cell.x && p.y >= origin.y && p.y < origin.y + cell.y) return bg;

    float3 d[7];
    [unroll] for (int k = 0; k < 7; k++)
        d[k] = round(load(origin + float2((-k - 1 + 0.5) * cell.x, cell.y * 0.5)).rgb * 255.0);

    int event = (int)d[0].x % 16;
    int motion = (int)d[0].x / 16;
    float t = d[0].y / 255.0;
    Range r;
    r.cell = cell;
    r.row = d[0].z;
    r.col = d[1].x * 16 + floor(d[1].y / 16);
    r.len = fmod(d[1].y, 16) * 256 + d[1].z;
    r.width = d[2].x * 16 + floor(d[2].y / 16);
    r.grid = float2(origin.x - (r.width - 1) * cell.x, origin.y);
    float oldCol = fmod(d[2].y, 16) * 256 + d[2].z;
    float3 colorA = d[3] / 255.0, colorB = d[4] / 255.0;

    if (event == MOVE) {
        float2 from = r.grid + (float2(oldCol, r.len) + 0.5) * cell;
        float2 to = r.grid + (float2(r.col, r.row) + 0.5) * cell;
        return smear(color, bg, p, from, to, cell, t, colorA, colorB);
    }
    if (event == SELECT) {
        float i = indexOf(r, floor((p - r.grid) / cell));
        if (i < 0) return color;
        float x = i + frac((p.x - r.grid.x) / cell.x);
        float head = lerp(-4.0, r.len + 4.0, easeInOut(t));
        return lit(color, colorB, glow(x - head, 3.0) * 0.55);
    }
    if (r.len < 1) return color;
    float3 e1 = d[5] / 255.0, e2 = d[6] / 255.0;
    if (farFrom(p, r, max(r.cell * float2(3.0, 1.5), float2(40.0, 45.0) * Scale))) return color;

    float4 result;
    if (motion == PARTICLES) {
        bool leaving = event == BURST || event == SUBMIT;
        if (event == TYPE) {  // only the newest letter gathers
            r.col += r.len - 1;
            r.len = 1;
        }
        result = particles(color, bg, p, r, event == SUBMIT ? t / 0.8 : leaving ? t : 1 - t);
    } else {
        result = letters(color, bg, p, r, event, motion, t, e1, e2);
    }
    // A submitted command stays in the scrollback, so it fades back in.
    if (event == SUBMIT) result = lerp(result, color, smoothstep(0.8, 1.0, t));
    return result;
}
