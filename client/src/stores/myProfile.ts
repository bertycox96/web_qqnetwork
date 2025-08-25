import { getCurrentUser } from "@/services/userService";
import { defineStore } from "pinia";
import { Toast } from "toaster-js";
import avatarMock from "../assets/avatarMock.png";

export const useMyProfileStore = defineStore({
  id: "myProfile",
  state: () => ({
    isLoading: true,
    profile: null as User | null,
  }),
  // getters: {
  //   profile: (state) => state.profile,
  //   isLoading: (state) => state.isLoading,
  // },
  actions: {
    setIsLoagin(isLoagin: boolean) {
      this.isLoading = isLoagin;
    },
    setProfile(profile: User) {
      this.profile = profile;
    },
    async fetchMyProfile(): Promise<User | null> {
      const user = await getCurrentUser();
      this.setProfile(user);
      this.setIsLoagin(!user);
      if (!user) {
        new Toast("Не удалось загрузить профиль");
      }
      return user;
    },
  },
});
