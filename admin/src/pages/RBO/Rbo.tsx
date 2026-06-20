import AddMovie from "@/components/Modals/AddMovie";
import Spinner from "@/components/Spinner/Spinner";
import { useFetchMovies, useImageURL, useNavigate } from "@/hooks";
import { useState } from "react";

type Props = {};
export default function Rbo({}: Props) {
  const [isModalOpen, setIsModalOpen] = useState(false);
  const { cleanedMovies, isLoading, isError } = useFetchMovies();

  const navigate = useNavigate();
  const { imageLink } = useImageURL();

  {
    isLoading && <Spinner />;
  }
  {
    isError && <div>Something went wrong</div>;
  }

  return (
    <div className="relative">
      {isModalOpen && <AddMovie onClose={() => setIsModalOpen(false)} />}
      <h1 className="text-3xl font-impact bg-gradient-to-tr from-yellow-200 to-white bg-clip-text text-transparent">
        Magic Radio Box Office
      </h1>
      <p className="my-4">Latest Movies provided by Magic</p>
      <div className="grid grid-cols-1 md:grid-cols-5 gap-2 my-2">
        <button
          className="bg-yellow-400 px-4 py-2 rounded-md text-black"
          onClick={() => setIsModalOpen(true)}>
          Add Movie
        </button>
        <input
          type="text"
          name="find-movie"
          className="h-full col-span-4 rounded-md px-2"
          placeholder="Search for rbo movie ..."
        />
      </div>
      <div className="grid md:grid-cols-2 lg:grid-cols-4 gap-4 max-h-[calc(100vh-15rem)] overflow-y-auto">
        {cleanedMovies
          ?.sort(
            (a, b) =>
              new Date(b.advanced_screening_date).getTime() -
              new Date(a.advanced_screening_date).getTime()
          )
          .map(movie => (
            <div
              key={movie.id}
              className="bg-yellow-100/80 text-black dark:text-white dark:bg-gray-700 rounded-md overflow-hidden h-[41em] flex flex-col"
              onClick={() =>
                navigate(`/dashboard/movie/${movie.title.replace(/\s/g, "")}`)
              }>
              <img
                src={imageLink + movie.movie_image}
                alt={movie.title}
                className="w-full h-80 object-cover object-top"
              />
              <div className="p-4 flex-grow h-full flex flex-col justify-between">
                <div className="flex-grow">
                  <p>{movie.title}</p>
                  <div className="w-full h-[1px] bg-gray-400 my-2"></div>
                  <p className="text-sm my-1">{movie.content}</p>
                </div>
                <div>
                  <p className="text-xs">
                    Advanced Screening Date: {movie.advanced_screening_date}
                  </p>
                  <p className="text-xs">
                    Location: {movie.location_cinema} at {movie.screening_time}
                  </p>
                </div>
                <p className="text-xs my-1">
                  Category: {movie.category.map(cat => cat).join(", ")}
                </p>
              </div>
            </div>
          ))}
      </div>
    </div>
  );
}
