import Spinner from "../Spinner/Spinner";

type SubmitButtonProps = {
  loading: boolean;
  className: string;
  onClose?: React.Dispatch<React.SetStateAction<boolean>>;
};

export default function SubmitButton({
  loading,
  className,
  onClose,
}: Partial<SubmitButtonProps>) {
  const handleToggle = () => onClose && onClose(false);

  return (
    <button
      type="submit"
      disabled={loading}
      onClick={handleToggle}
      className={`${className} flex items-center justify-center gap-2 bg-blue-500 text-white px-4 py-2 rounded-md mt-4 transition ${
        loading ? "opacity-50 cursor-not-allowed" : "hover:bg-blue-600"
      }`}>
      {loading ? <Spinner /> : "Submit"}
    </button>
  );
}
