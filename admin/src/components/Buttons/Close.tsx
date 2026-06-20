import { X } from "lucide-react";

export default function CloseButton({ onClose }: { onClose: () => void }) {
  return (
    <button
      onClick={onClose}
      className="absolute top-2 right-2 p-2 rounded-full hover:bg-gray-200 focus:ring-2 focus:ring-gray-400"
      aria-label="Close">
      <X className="text-black text-xl" />
    </button>
  );
}
