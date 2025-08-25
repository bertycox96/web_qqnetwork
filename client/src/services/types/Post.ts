type ServicePost = {
  user_id: number;
  post_id: number;
  message: string;
  creation_date: number;
  is_deleted: boolean;
};

type PostView = ServicePost & { reposted_from: PostView };

type CreatePost = {
  message: string;

  source_post_id?: number;
};

export type { ServicePost, PostView, CreatePost };
