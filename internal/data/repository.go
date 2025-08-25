package data

type IRepository struct {
	IUserRepository
	IFollowerRepository
	IPostRepository
	IWallRepository
}
