import { Navigate, Route, Routes } from "react-router";
import Layout from "./features/Layout";
import NotFoundPage from "./features/NotFoundPage";
import { AccountSettings, ProfileSettings } from "./features/settings";
import AddPhotoPage from "./pages/AddPhotoPage";
import AuthPage from "./pages/AuthPage";
import HomePage from "./pages/HomePage";
import MyProfilePageRedirect from "./pages/MyProfilePageRedirect";
import PhotoPage from "./pages/PhotoPage";
import ProfilePage from "./pages/ProfilePage";
import ProtectedPage from "./pages/ProtectedPage";
import SettingsPage from "./pages/SettingsPage";

function App() {
  return (
    <div className="app">
      <Routes>
        <Route element={<Layout />}>
          <Route path="/" element={<HomePage />} />
          <Route path="/login" element={<AuthPage mode="login" />} />
          <Route path="/signup" element={<AuthPage mode="signup" />} />

          <Route element={<ProtectedPage />}>
            <Route path="/profile" element={<MyProfilePageRedirect />} />
            <Route path="/settings" element={<SettingsPage />}>
              <Route index element={<Navigate to="profile" replace />} />
              <Route path="profile" element={<ProfileSettings />} />
              <Route path="account" element={<AccountSettings />} />
            </Route>
            <Route path="/upload" element={<AddPhotoPage />} />
          </Route>

          <Route path="/users/:username" element={<ProfilePage />} />
          <Route path="/users/:username/photos/:photoID" element={<PhotoPage />} />
          <Route path="*" element={<NotFoundPage />} />
        </Route>
      </Routes>
    </div>
  );
}

export default App;
