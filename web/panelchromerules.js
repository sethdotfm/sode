// Where the Panels icon goes. /panels needs a sign-in while the Panel pages lock is on, so a signed-out person gets the
// public directory, unless Public panels are off.
export const panelsHref = ({ user, cfg }) => (!user && cfg?.locks?.panel && cfg.publicPanels !== false ? 'panels/public' : 'panels');

// Who gets the Kiosk mode and Full width buttons: a signed-in person who can edit the panel. A panel that runs on its own
// key says canEdit false, so the owner and the Role count too.
export const mayShape = (who, panel) => !!panel && !!who?.user && (!!panel.canEdit || !!who.trusted || who.user === panel.owner);

export const headHidden = (kiosk, titleBar) => kiosk || !titleBar;

export const fullscreenWords = (on) => (on ? { icon: 'minimize', label: 'Leave full screen' } : { icon: 'maximize', label: 'Full screen' });

// The hash of a page's address with the kiosk flag that kioskOf (panelrules.js) reads.
export const withKiosk = (hash) => (/(?:^#|&)kiosk=1(?:&|$)/.test(hash) ? hash : `${hash.length > 1 ? `${hash}&` : '#'}kiosk=1`);
