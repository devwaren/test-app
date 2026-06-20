import { lazy } from "react";

const Home = lazy(() => import("./Home/Home.tsx"));
const NotFound404 = lazy(() => import("./404/NotFound.tsx"));
const Settings = lazy(() => import("./Settings/Settings.tsx"));
const News = lazy(() => import("./News/News.tsx"));
const Shows = lazy(() => import("./Shows/Shows.tsx"));
const ManageDJs = lazy(() => import("./ManageDJs/ManageDJs.tsx"));
const ManageConcerts = lazy(
  () => import("./ManageConcerts/ManageConcerts.tsx")
);
const MagicVideos = lazy(() => import("./MagicVideos/MagicVideos.tsx"));
const MusicVotes = lazy(() => import("./Music/MusicVotes.tsx"));
const Rbo = lazy(() => import("./RBO/Rbo.tsx"));
const RequestedSongs = lazy(
  () => import("./RequestedSongs/RequestedSongs.tsx")
);


export const pages = {
  Home,
  NotFound404,
  Settings,
  News,
  Shows,
  ManageDJs,
  ManageConcerts,
  MagicVideos,
  MusicVotes,
  Rbo,
  RequestedSongs,
};
