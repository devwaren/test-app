type ModalProps = {
  title: string;
  children: React.ReactNode;
  onClose: () => void;
};

export default function Modal({ title, children, onClose }: ModalProps) {
  return (
    <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50">
      <div className="bg-gray-800 rounded-lg shadow-lg p-6 w-[90%] max-w-lg">
        <div className="flex justify-between items-center mb-4">
          <h2 className="text-lg text-yellow-300">{title}</h2>
          <button
            className="text-white bg-red-600 px-2 py-1 rounded"
            onClick={onClose}>
            Close
          </button>
        </div>
        <div>{children}</div>
      </div>
    </div>
  );
}
