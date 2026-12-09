import { useParams } from "react-router";
import NotFoundPage from "../features/NotFoundPage";
import { PhotoInfo, PhotoShell } from "../features/photos";
import { ProfileNotAvailable, useProfile } from "../features/profile";
import { isNotFoundError } from "../services/api";

const PhotoPage = () => {
  const { username } = useParams<{ username: string }>();
  const { photoID } = useParams<{ photoID: string }>();
  const { isPending, isError, error, data: user } = useProfile(username);

  if (!username || !photoID || isNotFoundError(error)) {
    return <NotFoundPage />;
  }

  if (isError) {
    return <ProfileNotAvailable />;
  }

  if (isPending || !user) return null;

  if (!user.canViewPhotos) {
    return <ProfileNotAvailable />;
  }

  return (
    <PhotoShell>
      <PhotoInfo profile={user} photoID={photoID} />
    </PhotoShell>
  );
};

export default PhotoPage;
