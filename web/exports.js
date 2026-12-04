const audioURLs = new Set();

function artifactURL(artifact) {
  const bytes = Uint8Array.from(atob(artifact.data), char => char.charCodeAt(0));
  return URL.createObjectURL(new Blob([bytes], {type: artifact.mime}));
}

function download(artifact) {
  const url = artifactURL(artifact);
  const link = document.createElement('a');
  link.href = url;
  link.download = artifact.name;
  link.click();
  setTimeout(() => URL.revokeObjectURL(url), 2000);
}

export function renderArtifacts(root, artifacts) {
  root.replaceChildren();
  for (const url of audioURLs) URL.revokeObjectURL(url);
  audioURLs.clear();
  for (const artifact of artifacts) {
    const button = document.createElement('button');
    button.type = 'button';
    button.textContent = `下载 ${artifact.name}`;
    button.addEventListener('click', () => download(artifact));
    const group = document.createElement('div');
    group.append(button);
    if (artifact.mime === 'audio/wav') {
      const player = document.createElement('audio');
      player.controls = true;
      player.preload = 'metadata';
      player.setAttribute('aria-label', `试听 ${artifact.name}`);
      const url = artifactURL(artifact);
      player.src = url;
      audioURLs.add(url);
      group.append(player);
    }
    root.append(group);
  }
}
