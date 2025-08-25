import { BASE_URL } from "@/consts";
import type Post from "@/types/Post";
import type { CreatePost, ServicePost } from "./types/Post";

export function createPost(post: CreatePost): Promise<Post | null> {
  return new Promise((resolve) => {
    fetch(`${BASE_URL}/post`, {
      method: "POST",
      body: JSON.stringify(post),
      headers: {
        "Content-Type": "application/json; charset=UTF-8",
      },
    })
      .then((response) => response.json())
      .then((json) => {
        if (json.error || !json.data) {
          resolve(null);
        }
        resolve(servicePostToPost(json.data));
      })
      .catch(() => resolve(null));
  });
}

export function updatePost(postId: number, postText: string): Promise<Post | null> {
  return new Promise((resolve) => {
    fetch(`${BASE_URL}/post/${postId}`, {
      method: "PATCH",
      body: JSON.stringify({ message: postText }),
      headers: {
        "Content-Type": "application/json; charset=UTF-8;",
      },
    })
      .then((response) => response.json())
      .then((json) => {
        if (json.error || !json.data) {
          resolve(null);
        }
        resolve(servicePostToPost(json.data));
      })
      .catch(() => resolve(null));
  });
}

export function deletePost(postId: number): Promise<boolean> {
  return new Promise((resolve) => {
    fetch(`${BASE_URL}/post/${postId}`, {
      method: "DELETE",
      headers: {
        "Content-Type": "application/json; charset=UTF-8",
      },
    })
      .then((response) => resolve(response.ok))
      .catch(() => resolve(false));
  });
}

export function getUsersPost(userId: number): Promise<Post[] | null> {
  return new Promise((resolve) => {
    fetch(`${BASE_URL}/post?userId=${userId}`, {
      method: "GET",
      headers: {
        "Content-Type": "application/json; charset=UTF-8",
      },
    })
      .then((response) => response.json())
      .then((json) => {
        if (json.error) {
          resolve(null);
        }
        resolve(json.data.map(servicePostToPost));
      })
      .catch(() => resolve(null));
  });
}

export function servicePostToPost(servicePost: ServicePost): Post {
  return {
    id: servicePost.post_id,
    text: servicePost.message,
    date: new Date(servicePost.creation_date).toLocaleDateString(),
  };
}
