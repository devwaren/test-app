import { useNavigate } from "@/hooks/useNavigate";

type Props = {};

export default function Analytics({}: Props) {
  const navigate = useNavigate();

  return (
    <div className="flex items-center justify-center w-full h-screen">
      <div className="flex items-center justify-center flex-col">
        <h2 className="text-3xl font-impact">Opps!</h2>
        <div className="w-full h-[1px] bg-gray-400 my-2"></div>
        <p>Dashboard Analytics Currently adding in the future</p>
        <p>Note: Dev Waren</p>

        <div
          className="bg-black text-white py-2 px-4 rounded-2xl relative z-10 mt-6"
          onClick={() => navigate("/dashboard/news")}>
          <button>Proceed to News Post</button>
        </div>
      </div>
    </div>
  );
}
