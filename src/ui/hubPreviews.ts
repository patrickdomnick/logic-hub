/**
 * Inline SVG art for the Hub carousel and tab strip.
 * Previews carry gentle CSS animations (orbs, spinning prisms, trail pulse)
 * that pause automatically when `#app-shell[data-motion='off']` (Battery Saver / reduced motion).
 */

export function buildGameGlyphSvg(gameId: string): string {
  if (gameId === 'bridges') {
    return `<svg viewBox="0 0 32 32" class="hub-tab-glyph" aria-hidden="true">
      <line x1="9" y1="10" x2="23" y2="10" stroke="currentColor" stroke-width="2.2" stroke-linecap="round"/>
      <line x1="9" y1="10" x2="9" y2="23" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" opacity="0.7"/>
      <circle cx="9" cy="10" r="5" fill="#f3efe6" stroke="currentColor" stroke-width="1.6"/>
      <circle cx="23" cy="10" r="4.2" fill="#f3efe6" stroke="currentColor" stroke-width="1.6"/>
      <circle cx="9" cy="23" r="4.2" fill="#f3efe6" stroke="currentColor" stroke-width="1.6"/>
    </svg>`;
  }
  if (gameId === 'chambers') {
    return `<svg viewBox="0 0 32 32" class="hub-tab-glyph" aria-hidden="true">
      <rect x="4" y="4" width="24" height="24" rx="4" fill="none" stroke="currentColor" stroke-width="1.6" opacity="0.6"/>
      <line x1="16" y1="4" x2="16" y2="16" stroke="currentColor" stroke-width="1.6" opacity="0.6"/>
      <line x1="4" y1="16" x2="28" y2="16" stroke="currentColor" stroke-width="1.6" opacity="0.6"/>
      <polygon points="10,6.5 11.6,9 14.5,10 11.6,11 10,13.5 8.4,11 5.5,10 8.4,9" fill="currentColor"/>
      <polygon points="22,18.5 23.6,21 26.5,22 23.6,23 22,25.5 20.4,23 17.5,22 20.4,21" fill="currentColor"/>
    </svg>`;
  }
  if (gameId === 'steps') {
    return `<svg viewBox="0 0 32 32" class="hub-tab-glyph" aria-hidden="true">
      <polyline points="7,23 7,9 16,9 16,22 25,22 25,10" fill="none" stroke="currentColor" stroke-width="2.3" stroke-linecap="round" stroke-linejoin="round"/>
      <circle cx="7" cy="23" r="3.8" fill="#f3efe6" stroke="currentColor" stroke-width="1.5"/>
      <circle cx="16" cy="9" r="2.2" fill="currentColor"/>
      <rect x="22.8" y="6" width="4.4" height="4.4" rx="1" fill="#34d399"/>
    </svg>`;
  }
  return `<svg viewBox="0 0 32 32" class="hub-tab-glyph" aria-hidden="true">
    <polyline points="7,7 25,7 25,16 16,16 16,25 7,25 7,7" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linejoin="round" stroke-linecap="round"/>
    <text x="12" y="15.5" font-size="7.5" font-weight="800" fill="currentColor" text-anchor="middle">3</text>
  </svg>`;
}

export function buildGamePreviewSvg(gameId: string): string {
  if (gameId === 'bridges') {
    return `<svg viewBox="0 0 168 96" class="hub-preview-svg" aria-hidden="true">
      <rect x="3" y="3" width="162" height="90" rx="10" fill="#131926" stroke="#c89d54" stroke-opacity="0.48" stroke-width="1.5"/>
      <rect x="9" y="9" width="150" height="78" rx="7" fill="#1a2233" stroke="#2c3852" stroke-width="1"/>
      <line x1="42" y1="27" x2="102" y2="27" stroke="#4fd1c5" stroke-width="2.5" stroke-linecap="round"/>
      <line x1="42" y1="33" x2="102" y2="33" stroke="#4fd1c5" stroke-width="2.5" stroke-linecap="round"/>
      <line x1="42" y1="30" x2="42" y2="68" stroke="#63b3ed" stroke-width="3" stroke-linecap="round"/>
      <line x1="102" y1="30" x2="102" y2="68" stroke="#c89d54" stroke-width="3" stroke-linecap="round"/>
      <line x1="42" y1="68" x2="132" y2="68" stroke="#4fd1c5" stroke-width="2.5" stroke-linecap="round"/>
      <circle class="pv-orb" r="2.6" fill="#fff7d6" style="offset-path: path('M42 27 H102'); animation-duration: 2.6s"/>
      <circle class="pv-orb" r="2.6" fill="#fff7d6" style="offset-path: path('M102 33 H42'); animation-duration: 3.1s"/>
      <circle class="pv-orb" r="2.6" fill="#fff7d6" style="offset-path: path('M42 30 V68'); animation-duration: 2.2s"/>
      <circle class="pv-orb" r="2.6" fill="#fff7d6" style="offset-path: path('M102 68 H132'); animation-duration: 1.6s"/>
      <circle cx="42" cy="30" r="13" fill="#f3efe6" stroke="#c89d54" stroke-width="2"/>
      <text x="42" y="34" text-anchor="middle" font-size="11" font-weight="800" fill="#121824">3</text>
      <circle cx="102" cy="30" r="13" fill="#e2e8f0" stroke="#4fd1c5" stroke-width="2"/>
      <text x="102" y="34" text-anchor="middle" font-size="11" font-weight="800" fill="#121824">3</text>
      <circle cx="42" cy="68" r="11" fill="#f3efe6" stroke="#c89d54" stroke-width="2"/>
      <text x="42" y="72" text-anchor="middle" font-size="10" font-weight="800" fill="#121824">2</text>
      <circle cx="102" cy="68" r="11" fill="#e2e8f0" stroke="#4fd1c5" stroke-width="2"/>
      <text x="102" y="72" text-anchor="middle" font-size="10" font-weight="800" fill="#121824">1</text>
      <circle cx="136" cy="68" r="10" fill="#f3efe6" stroke="#64748b" stroke-width="1.5"/>
      <text x="136" y="72" text-anchor="middle" font-size="10" font-weight="800" fill="#121824">1</text>
    </svg>`;
  }

  if (gameId === 'steps') {
    return `<svg viewBox="0 0 168 96" class="hub-preview-svg" aria-hidden="true">
      <rect x="3" y="3" width="162" height="90" rx="10" fill="#131926" stroke="#c89d54" stroke-opacity="0.48" stroke-width="1.5"/>
      <path d="M24 18 H144 V78 H24 Z M72 38 H96 V58 H72 Z" fill="#1e293d" fill-rule="evenodd" stroke="#c89d54" stroke-opacity="0.65" stroke-width="1.6"/>
      <rect x="74" y="40" width="20" height="16" rx="2" fill="#0f1522" stroke="#c89d54" stroke-opacity="0.5" stroke-width="1"/>
      <polyline points="38,66 38,30 62,30 106,30 106,66 132,66 132,30 145,30" fill="none" stroke="#4fd1c5" stroke-width="4" stroke-linecap="round" stroke-linejoin="round"/>
      <polyline class="pv-pulse" pathLength="100" points="38,66 38,30 62,30 106,30 106,66 132,66 132,30 145,30" fill="none" stroke="#fff7d6" stroke-width="3.6" stroke-linecap="round" stroke-linejoin="round"/>
      <circle cx="38" cy="66" r="10" fill="#1c2638" stroke="#f6c15c" stroke-width="2.2"/>
      <text x="38" y="70" text-anchor="middle" font-size="11" font-weight="800" fill="#fff7d6">2</text>
      <circle cx="62" cy="30" r="3.4" fill="#fff7d6"/>
      <circle cx="106" cy="30" r="9.5" fill="#1c2638" stroke="#4fd1c5" stroke-width="2"/>
      <text x="106" y="34" text-anchor="middle" font-size="11" font-weight="800" fill="#f3efe6">3</text>
      <circle cx="106" cy="66" r="3.4" fill="#fff7d6"/>
      <circle cx="132" cy="66" r="3.4" fill="#fff7d6"/>
      <rect x="142" y="22" width="6" height="16" rx="2" fill="#34d399"/>
    </svg>`;
  }

  if (gameId === 'trails') {
    return `<svg viewBox="0 0 168 96" class="hub-preview-svg" aria-hidden="true">
      <rect x="3" y="3" width="162" height="90" rx="10" fill="#131926" stroke="#c89d54" stroke-opacity="0.48" stroke-width="1.5"/>
      <rect x="9" y="9" width="150" height="78" rx="7" fill="#1a2233" stroke="#2c3852" stroke-width="1"/>
      <rect x="86" y="41" width="30" height="26" fill="#0d121c"/>
      <polyline points="56,24 116,24 116,41 86,41 86,67 56,67 56,24" fill="none" stroke="#4fd1c5" stroke-width="4" stroke-linecap="round" stroke-linejoin="round"/>
      <polyline class="pv-pulse" pathLength="100" points="56,24 116,24 116,41 86,41 86,67 56,67 56,24" fill="none" stroke="#fff7d6" stroke-width="4" stroke-linecap="round" stroke-linejoin="round"/>
      <text x="71" y="50" text-anchor="middle" font-size="13" font-weight="800" fill="#f3efe6">3</text>
      <text x="101" y="37" text-anchor="middle" font-size="13" font-weight="800" fill="#f3efe6">2</text>
      <text x="130" y="60" text-anchor="middle" font-size="13" font-weight="800" fill="#64748b">×</text>
      <circle cx="56" cy="24" r="4" fill="#f6c15c"/>
    </svg>`;
  }

  return `<svg viewBox="0 0 168 96" class="hub-preview-svg" aria-hidden="true">
    <rect x="3" y="3" width="162" height="90" rx="10" fill="#151b28" stroke="#c89d54" stroke-opacity="0.48" stroke-width="1.5"/>
    <circle cx="46" cy="11" r="2.2" fill="#4fd1c5"/>
    <circle cx="53" cy="11" r="2.2" fill="#4fd1c5"/>
    <circle cx="80" cy="11" r="2.2" fill="#f6c15c"/>
    <circle cx="87" cy="11" r="2.2" fill="#2d3748"/>
    <circle cx="114" cy="11" r="2.2" fill="#4fd1c5"/>
    <circle cx="121" cy="11" r="2.2" fill="#4fd1c5"/>
    <rect x="28" y="18" width="112" height="68" rx="4" fill="#1d273b" stroke="#0d121c" stroke-width="2"/>
    <rect x="29" y="19" width="56" height="33" fill="#253653"/>
    <rect x="85" y="19" width="54" height="33" fill="#322c4a"/>
    <rect x="29" y="52" width="37" height="33" fill="#223b3b"/>
    <rect x="66" y="52" width="73" height="33" fill="#3a2f2e"/>
    <line x1="85" y1="18" x2="85" y2="52" stroke="#0b0f17" stroke-width="3"/>
    <line x1="28" y1="52" x2="140" y2="52" stroke="#0b0f17" stroke-width="3"/>
    <line x1="66" y1="52" x2="66" y2="86" stroke="#0b0f17" stroke-width="3"/>
    <circle class="pv-glow" cx="48" cy="35.5" r="9" fill="#f6c15c" opacity="0.18"/>
    <circle class="pv-glow" cx="118" cy="35.5" r="9" fill="#f6c15c" opacity="0.18" style="animation-delay: -1.4s"/>
    <circle class="pv-glow" cx="75" cy="68.5" r="9" fill="#4fd1c5" opacity="0.18" style="animation-delay: -0.7s"/>
    <polygon class="pv-star" points="48,27 52,33 58,35 52,38 48,44 44,38 38,35 44,33" fill="#f6c15c" stroke="#fff7d6" stroke-width="0.9"/>
    <polygon class="pv-star is-ccw" points="118,27 122,33 128,35 122,38 118,44 114,38 108,35 114,33" fill="#f6c15c" stroke="#fff7d6" stroke-width="0.9"/>
    <rect x="92" y="59" width="16" height="16" rx="3" fill="#0d111a" stroke="#52607a" stroke-width="1.4"/>
    <text x="48" y="72" text-anchor="middle" font-size="11" font-weight="700" fill="#718096">×</text>
    <polygon class="pv-star" points="75,60 79,66 85,68 79,71 75,77 71,71 65,68 71,66" fill="#4fd1c5" stroke="#e6fffa" stroke-width="0.9"/>
  </svg>`;
}
