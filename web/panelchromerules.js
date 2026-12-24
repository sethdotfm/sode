export const headHidden = (kiosk, titleBar) => kiosk || !titleBar;

export const fullscreenWords = (on) => (on ? { icon: 'minimize', label: 'Leave full screen' } : { icon: 'maximize', label: 'Full screen' });

// The hash of a page's address with the kiosk flag that kioskOf (panelrules.js) reads.
export const withKiosk = (hash) => (/(?:^#|&)kiosk=1(?:&|$)/.test(hash) ? hash : `${hash.length > 1 ? `${hash}&` : '#'}kiosk=1`);
