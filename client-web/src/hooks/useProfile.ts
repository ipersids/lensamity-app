import { useQuery } from "@tanstack/react-query";
import { ProfileQueryKey } from "../constants";
import usersService from "../services/users";

const useProfile = (username?: string) =>
  useQuery({
    queryKey: ProfileQueryKey(username ?? ""),
    queryFn: () => usersService.getUserProfile(username ?? ""),
    enabled: !!username,
    staleTime: 60_000,
    gcTime: 10 * 60_000,
  });

export default useProfile;
