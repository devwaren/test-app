import { lazy } from "react";

export { Form } from "./ui/Form.tsx";
export { cyclicRefRemover } from "./utils/cyclicremover.ts";
export { fetchWeather } from "./utils/fetchWeather.ts";
export { getEnv } from "./utils/getEnv.ts";

const Navbar = lazy(() => import("./Navbar/Navbar.tsx"));
const Sidebar = lazy(() => import("./Sidebar/Sidebar.tsx"));
const Load = lazy(() => import("./ui/Load.tsx"));
const SelectedMovie = lazy(
  () => import("./Selectives/SelectiveMovie/SelectedMovie.tsx")
);
const SelectiveConcert = lazy(
  () => import("./Selectives/SelectiveConcert/SelectiveConcert.tsx")
);
const AddMovie = lazy(() => import("./Modals/AddMovie.tsx"));
const AddNews = lazy(() => import("./Modals/AddNews.tsx"));
const AddSpotifyMusic = lazy(() => import("./Modals/AddSpotifyMusic.tsx"));
const AddMagicVideos = lazy(() => import("./Modals/AddMagicVideos.tsx"));
const SubmitButton = lazy(() => import("./Buttons/SubmitButton.tsx"));
const CloseButton = lazy(() => import("./Buttons/Close.tsx"));
const AddShows = lazy(() => import("./Modals/AddShows.tsx"));
const Icons = lazy(() => import("./icons/Icons.tsx"));

export {
  Navbar,
  Sidebar,
  Load,
  SelectedMovie,
  SelectiveConcert,
  AddMovie,
  AddShows,
  AddNews,
  AddSpotifyMusic,
  AddMagicVideos,
  SubmitButton,
  CloseButton,
  Icons,
};
