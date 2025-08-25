type Post = {
  // lastName: string;
  id: number;
  // firstName: string;
  // username: string;
  // avatarLink: string;
  date: string; //TODO change type to Date
  text: string;
  repostedFrom?: Post;
};

export default Post;
