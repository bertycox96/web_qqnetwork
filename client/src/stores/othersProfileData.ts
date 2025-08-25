import { deletePost, getUsersPost, updatePost } from "@/services/postService";
import { getUser } from "@/services/userService";
import type Post from "@/types/Post";
import { defineStore } from "pinia";
import { Toast } from "toaster-js";

export const useOthersProfileDataStore = defineStore({
  id: "othersProfileDataß",
  state: () => ({
    isPostsLoading: true,
    isProfileLoading: true,
    posts: [] as Post[],
    profile: null as User | null,
  }),
  getters: {
    isLoading: (state) => state.isPostsLoading || state.isProfileLoading,
  },
  actions: {
    setIsProfileLoagin(isProfileLoading: boolean) {
      this.isProfileLoading = isProfileLoading;
    },
    setIsPostsLoagin(isPostsLoading: boolean) {
      this.isPostsLoading = isPostsLoading;
    },
    setPosts(posts: Post[]) {
      this.posts = posts;
    },
    setProfile(profile: User) {
      this.profile = profile;
    },
    async fetchPosts(userId: number): Promise<Post[] | null> {
      const posts = await getUsersPost(userId);
      this.setPosts(posts ?? []);
      this.setIsPostsLoagin(!posts);
      if (!posts) {
        new Toast("Не удалось загрузить посты");
      }
      return posts;
    },
    async fetchProfile(userId: number): Promise<User | null> {
      const user = await getUser(userId);
      this.setProfile(user);
      this.setIsProfileLoagin(!user);
      if (!user) {
        new Toast("Не удалось загрузить профиль");
      }
      return user;
    },
    fetchData(userId: number) {
      this.fetchProfile(userId);
      this.fetchPosts(userId);
    },
  },
});
