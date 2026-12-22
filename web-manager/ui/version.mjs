import {readFile} from 'node:fs/promises';

// Bind the badge to the installed plugin, even when the device is offline.
export function formatBadge(version) {
  const match = /^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(?:-(alpha|beta|rc)\.([1-9]\d*))?$/.exec(version);
  if (!match || match[0] !== version) throw Error('Unsupported plugin version');
  const [,major,minor,patch,channel,number] = match;
  const base = 'v' + major + '.' + minor + (patch === '0' ? '' : '.' + patch);
  return channel ? base + ' ' + channel.toUpperCase() + number : base;
}

export const {version} = JSON.parse(await readFile(new URL('../../package.json', import.meta.url), 'utf8'));
export const badge = formatBadge(version);

export function renderPanel(template) {
  const marker = '@@PLUGIN_BADGE@@';
  if (template.split(marker).length !== 2 || !template.includes('<span class="ver-badge">' + marker + '</span>')) {
    throw Error('Expected one plugin version badge placeholder');
  }
  return template.replace(marker, badge);
}
