// The routers of a Rights editor (draftOf in rightsrules.js), in the order of the hello. Each has its name, its
// numberOffset and its count of levels. Before the first hello it is one router with no UID.
import { S, routerData } from './core.js';
import { routerName } from './routerlinkrules.js';

const row = (rt) => ({ uid: rt.uid, prefix: rt.prefix, name: routerName(rt), off: rt.off, levels: rt.levels.length });

export const rightsRouters = () => (S.routers.length ? S.routers.map((r) => row(routerData(r.uid))) : [row(routerData(''))]);
