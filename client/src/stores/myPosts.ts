import { deletePost, getUsersPost, updatePost } from "@/services/postService";
import type Post from "@/types/Post";
import { defineStore } from "pinia";
import { Toast } from "toaster-js";

export const useMyPostsStore = defineStore({
  id: "myPosts",
  state: () => ({
    isLoading: true,
    posts: [] as Post[],
  }),
  // getters: {
  //   allMyPosts: (state) => state.posts,
  //   isLoading: (state) => state.isLoading,
  // },
  actions: {
    setIsLoagin(isLoagin: boolean) {
      this.isLoading = isLoagin;
    },
    setPosts(posts: Post[]) {
      this.posts = posts;
    },
    async editPost(postId: number, postText: string) {
      const editedPost = await updatePost(postId, postText);
      if (editedPost) {
        new Toast("Пост успешно отредактирован");
        this.posts = this.posts.map((post) =>
          post.id === editedPost.id
            ? {
                ...post,
                text: editedPost.text,
              }
            : post,
        );
      } else {
        new Toast("Не удалось удалить пост");
      }
    },
    async removePost(postId: number) {
      const removed = await deletePost(postId);
      if (removed) {
        new Toast("Пост успешно удален");
        this.posts = this.posts.filter((post) => post.id !== postId);
      } else {
        new Toast("Не удалось удалить пост");
      }
    },
    async fetchMyPosts(userId: number): Promise<Post[] | null> {
      const posts = await getUsersPost(userId);
      this.setPosts(posts ?? []);
      this.setIsLoagin(!posts);
      if (!posts) {
        new Toast("Не удалось загрузить посты");
      }
      return posts;
    },
  },
});
