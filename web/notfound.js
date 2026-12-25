// Entry for the page the server sends for an unknown path: the one page header (panelsbar.js) and the way back.
import { connect } from './core.js';
import './lock.js';
import './inboxdialog.js';
import './palette.js';
import './homekey.js';
import './themekey.js';
import './manualkey.js';
import { panelsBar } from './panelsbar.js';

panelsBar(document.querySelector('.sode-notfound__head'));
connect();
