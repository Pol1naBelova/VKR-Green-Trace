import { createBrowserRouter } from "react-router-dom";
import { ROUTES } from "../utils/routes";

import { HomePage } from "../pages/HomePage/HomePage";
import { LoginPage } from "../pages/LoginPage/LoginPage";
import { RegisterPage } from "../pages/RegisterPage/RegisterPage";
import { MapPage } from "../pages/MapPage/MapPage";
import { BrandsPage } from "../pages/BrandsPage/BrandsPage";
import { ArticlesPage } from "../pages/ArticlesPage/ArticlesPage";
import { EventsPage } from "../pages/EventsPage/EventsPage";
import { StatsPage } from "../pages/StatsPage/StatsPage";
import { ProfilePage } from "../pages/ProfilePage/ProfilePage";
import { ModeratorPage } from "../pages/ModeratorPage/ModeratorPage";
import { Layout } from "../components/Layout/Layout";

export const router = createBrowserRouter([
  {
    path: ROUTES.HOME,
    element: <Layout />,
    children: [
      {
        index: true,
        element: <HomePage />,
      },
      {
        path: ROUTES.LOGIN,
        element: <LoginPage />,
      },
      {
        path: ROUTES.REGISTER,
        element: <RegisterPage />,
      },
      {
        path: ROUTES.MAP,
        element: <MapPage />,
      },
      {
        path: ROUTES.BRANDS,
        element: <BrandsPage />,
      },
      {
        path: ROUTES.ARTICLES,
        element: <ArticlesPage />,
      },
      {
        path: ROUTES.EVENTS,
        element: <EventsPage />,
      },
      {
        path: ROUTES.STATS,
        element: <StatsPage />,
      },
      {
        path: ROUTES.PROFILE,
        element: <ProfilePage />,
      },
      {
        path: ROUTES.MODERATOR,
        element: <ModeratorPage />,
      },
    ],
  },
]);
