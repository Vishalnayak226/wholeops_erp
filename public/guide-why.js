// Why Guide cannot do a job, in words a person would use (item 557.4): what
// stands in the way, then what to do about it. Every stop in view-guide.js,
// guide-jobs.js and guide-box.js takes its words from here, so a missing right,
// a module that is off, a name nobody has, a document not ready, a lost line
// and a refusal by the server each read as what they are. The text functions
// are pure, tested by guide-type.test.mjs.

const low = s => String(s || '').toLowerCase();
const an = s => (/^[aeiou]/i.test(s) ? `an ${s}` : `a ${s}`);

/** A job that stops for a reason a person can read; the message is that reason. */
export class Stopped extends Error {}

// --- Rights -----------------------------------------------------------------------

/** "Your role (Cashier) cannot make a purchase order. An admin can allow it in Settings › Roles." */
export const noRight = (what, role = '') => `Your role${role ? ` (${role})` : ''} cannot ${what}. An admin can allow it in Settings › Roles.`;
export const switchedOff = name => `${name} is not switched on for your company. Settings › Subscription shows what is on.`;

// --- Nothing by that name ----------------------------------------------------------

/** near: the nearest are offered beside it. add: this person may make a new one. */
export function notFound(label, said, { near = false, add = false } = {}) {
  return `No ${low(label)} is called “${said}”. ${near ? 'Did you mean one of these?' : add ? 'Check the spelling, or add it as new.' : 'Check the spelling.'}`;
}
export const noDocument = (label, ref) => `There is no ${label ? low(label) : 'document'} ${ref} that you can open. Check the number. It may also belong to a store you cannot see.`;
export const noStore = said => `You have no store called “${said}”. An admin can give you one in Settings › Users.`;
export const noStock = store => `${store} has no stock available now.`;
export const tooMany = (what, have, store) => (have ? `${what}: only ${have} at ${store}.` : `${what}: none at ${store}.`);
export const noStockOf = (store, said) => `${store} has nothing in stock called “${said}”. Check the spelling.`;
export const several = (n, label, said) => `${n} ${low(label)} records match “${said}”. Which one?`;

// --- Not ready --------------------------------------------------------------------

const STATES = [
  [/draft/i, 'still a draft. Submit it first.'],
  [/pending|waiting|submitted|for approval/i, 'waiting for approval. Approve it first.'],
  [/reject|sent back/i, 'rejected. Correct it and send it again.'],
  [/cancel|void/i, 'cancelled. Make a new one instead.'],
  [/partial/i, 'partly done.'],
  [/closed|complete|received|paid|settled|delivered|posted|done/i, 'finished already.'],
  [/hold|blocked/i, 'on hold. Release it first.'],
  [/inactive|disabled/i, 'switched off. Make it active first.'],
];
/** "PO 42 cannot be received: it is still a draft. Submit it first." */
export function notReady(name, verbed, status) {
  const hit = STATES.find(([re]) => re.test(status || ''));
  return `${name} cannot be ${verbed}: it is ${hit ? hit[1] : status ? `${status}.` : 'not ready.'}`;
}
/** An action its own page does not offer, or offers switched off. */
export function notOffered(verb, name, { status = '', off = '', why = '', others = false } = {}) {
  if (off) return `“${off}” is switched off for ${name} now${why ? `: ${why.replace(/\.?$/, '.')}` : status ? `, because it is ${status}.` : '.'}`;
  const tail = others ? ' You can do these:' : ' Your role may not allow it, or it is done elsewhere.';
  return `${name}${status ? ` is ${status}, and` : ''} has no “${verb}” for you.${tail}`;
}

// --- The line and the server --------------------------------------------------------

/** A call that got no good answer: what happened and what to do. said = the server's own words; what = what was being done. */
export function failed(status, said = '', { what = '', role = '' } = {}) {
  if (!status) return 'The ERP did not answer. Nothing was saved. Check the internet, then press Go again.';
  if (status === 403) return said && !/^You do not have permission/i.test(said) ? said : noRight(what || 'see this', role);
  if (status === 404) return said || 'It is not there any more. Someone may have removed it.';
  if (status === 409) return said || 'Someone changed this at the same time. Press Go again.';
  if (status >= 500) return 'The ERP had a problem answering. Nothing was saved. Try again in a minute, and tell your admin if it stays.';
  return said || 'The ERP did not accept that. Nothing was saved.';
}
export const broke = 'Something went wrong in Guide. Nothing was saved. Press Go again, or open the screen from the menu.';

// --- Not understood ------------------------------------------------------------------

/** What Guide could not make of the words; odd = the words it does not know. */
export function notRead(text, odd = [], { near = false } = {}) {
  const what = odd.length === 1 ? `I do not know the word “${odd[0]}”.` : odd.length ? `I do not know these words: ${odd.slice(0, 3).map(w => `“${w}”`).join(', ')}.` : `I could not tell what to do with “${text}”.`;
  return `${what} ${near ? 'These are the nearest things I can do:' : 'Start with what to do, like “order”, “receive” or “open”.'}`;
}
/** What is still missing from a job, as one sentence. */
export const missing = needs => (needs.length ? `It still needs ${needs.length > 1 ? `${needs.slice(0, -1).join(', ')} and ${needs[needs.length - 1]}` : needs[0]}.` : '');
export const noFit = (said, field, kind) => `“${said}” does not fit ${field}. It takes ${kind}.`;
/** What a box takes, in words. field = { type, options, link }. */
export function takes(field, label = '') {
  const t = low(field.type);
  if ((field.options || []).length) return 'one of these:';
  if (/^date/.test(t)) return 'a date, like 5 Dec 2026';
  if (/^(?:int|float|currency|number|percent|decimal)/.test(t)) return 'a number';
  if (/^check|bool/.test(t)) return 'yes or no';
  return field.link ? `${an(low(label || field.link))} on file` : 'text';
}
