// Drawn signature: own state (strokes), own render function.
const canvas = document.getElementById('signature-pad');
if (canvas) {
  const ctx = canvas.getContext('2d');
  const output = document.getElementById('signature');
  const undo = document.getElementById('signature-undo');
  const clear = document.getElementById('signature-clear');
  let strokes = [];
  let current = null;

  function render() {
    ctx.clearRect(0, 0, canvas.width, canvas.height);
    ctx.lineWidth = 2.5;
    ctx.lineCap = ctx.lineJoin = 'round';
    ctx.strokeStyle = '#111';
    for (const [first, ...rest] of strokes) {
      ctx.beginPath();
      ctx.moveTo(first.x, first.y);
      for (const p of [first, ...rest]) ctx.lineTo(p.x, p.y);
      ctx.stroke();
    }
    undo.disabled = clear.disabled = strokes.length === 0;
  }

  // The canvas is scaled by CSS, so convert to canvas pixels.
  function point(event) {
    const box = canvas.getBoundingClientRect();
    return {
      x: (event.clientX - box.left) * canvas.width / box.width,
      y: (event.clientY - box.top) * canvas.height / box.height,
    };
  }

  canvas.addEventListener('pointerdown', event => {
    if (event.button !== 0) return;
    canvas.setPointerCapture(event.pointerId);
    current = [point(event)];
    strokes.push(current);
    render();
  });
  canvas.addEventListener('pointermove', event => {
    if (!current) return;
    current.push(point(event));
    render();
  });
  for (const type of ['pointerup', 'pointercancel']) {
    canvas.addEventListener(type, () => { current = null; });
  }
  undo.addEventListener('click', () => { strokes.pop(); render(); });
  clear.addEventListener('click', () => { strokes = []; render(); });
  canvas.closest('form').addEventListener('submit', () => {
    output.value = strokes.length ? canvas.toDataURL('image/png') : '';
  });
  render();
}
