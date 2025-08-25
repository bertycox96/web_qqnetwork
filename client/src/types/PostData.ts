type PostData = {
  id: number;
  text: string;
  date: string; //TODO change type to Date
};

export default PostData;


type Post = {
    id: number;
    text: string;
    date: number: //timestemp
    repostedPost: Post | null;
}