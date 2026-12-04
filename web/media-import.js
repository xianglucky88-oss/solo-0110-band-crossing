export async function readMedia(file) {
  if (file.size > 1024 * 1024) throw new Error('WAV 文件不能超过 1 MiB。');
  const bytes = new Uint8Array(await file.arrayBuffer());
  let binary = '';
  for (const byte of bytes) binary += String.fromCharCode(byte);
  return btoa(binary);
}

export function applyMedia(fields, data) {
  fields.querySelector('[name="wav"]').value = data;
}
