import Spinner from "@/components/Spinner/Spinner";
import { useFetchDjs, useImageURL } from "@/hooks";

type Props = {};
export default function ManageDJs({}: Props) {
  const { djs, isLoading, isError } = useFetchDjs();
  const { imageLink } = useImageURL();

  {
    isLoading && <Spinner />;
  }
  {
    isError && <div>Error</div>;
  }

  return (
    <div>
      <h1 className="text-3xl font-impact bg-gradient-to-tr from-yellow-200 to-white bg-clip-text text-transparent">
        Magic DJs
      </h1>
      <p className="my-4">DJ List from Magic</p>

      <div className="grid md:grid-cols-1 lg:grid-cols-2 gap-4 max-h-[calc(100vh-15rem)] overflow-y-auto">
        {djs?.map(
          ({
            id,
            dj_display_name,
            dj_profile,
            first_name,
            desc,
            day,
            time,
          }) => (
            <div
              key={id}
              className="p-4 border border-gray-300 rounded-md shadow-md grid grid-cols-2 gap-4 overflow-hidden">
              <div className="flex flex-col gap-4 justify-center">
                <div className="flex flex-col gap-4 flex-grow">
                  <img src={imageLink + dj_display_name} alt="" />
                  {desc.map((d, i) => (
                    <p key={i} className="text-sm">
                      {d}
                    </p>
                  ))}
                  <p>
                    from {day} at {time}
                  </p>
                </div>
                <div className="flex gap-4">
                  <button className="bg-blue-600 text-white px-4 py-2 rounded-md">
                    Edit
                  </button>
                  <button className="bg-red-600 text-white px-4 py-2 rounded-md">
                    Delete
                  </button>
                </div>
              </div>
              <div>
                <img
                  src={imageLink + dj_profile}
                  alt={first_name}
                  className="w-full h-full object-cover"
                />
              </div>
            </div>
          )
        )}
      </div>
    </div>
  );
}
