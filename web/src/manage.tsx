import { useEffect, useState } from "react";
import { createRoot } from "react-dom/client";

const encoder = new TextEncoder();

function SourceSize({ source, limit }: { source: HTMLTextAreaElement; limit: number }) {
  // Native form submissions encode line breaks as CRLF.
  const measure = () => encoder.encode(source.value.replaceAll("\n", "\r\n")).length;
  const [size, setSize] = useState(measure);
  useEffect(() => {
    const update = () => setSize(measure());
    source.addEventListener("input", update);
    return () => source.removeEventListener("input", update);
  }, [source]);

  const excess = size - limit;
  return (
    <output htmlFor="source" className="block mt-2 text-sm text-right tabular-nums">
      {excess > 0 ? (
        <strong className="text-red-800">{excess.toLocaleString()} bytes over limit</strong>
      ) : (
        <span className="text-muted">{size.toLocaleString()} / {limit.toLocaleString()} bytes</span>
      )}
    </output>
  );
}

const root = document.getElementById("source-size");
const source = document.querySelector<HTMLTextAreaElement>("#source");
if (root && source) {
  createRoot(root).render(<SourceSize source={source} limit={Number(root.dataset.limit)} />);
}
