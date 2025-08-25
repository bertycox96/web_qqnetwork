<script setup lang="ts">
import { onBeforeMount, ref } from "vue";
import { storeToRefs } from "pinia";
import Loader from "../components/Loader.vue";
import { useMyProfileStore } from "../stores/myProfile";
import { useMyPostsStore } from "../stores/myPosts";
import wallpaperMock from "../assets/wallpaperMock.png";
import MainLayout from "../layouts/MainLayout.vue";
import Post from "@/components/Post.vue";
import EditProfileModal from "@/components/EditProfileModal.vue";
import avatarMock from "../assets/avatarMock.png";

const myProfileStore = useMyProfileStore();
const myPostsStore = useMyPostsStore();

const { posts, isLoading: isPostsLoading } = storeToRefs(myPostsStore);
const { profile, isLoading: isProfileLoading } = storeToRefs(myProfileStore);
const editingPostId = ref<number | null>(null);

function removePost(postId: number) {
  myPostsStore.removePost(postId);
}

function starPostEditing(postId: number) {
  editingPostId.value = postId;
}

onBeforeMount(async () => {
  myPostsStore.setIsLoagin(true);
  myProfileStore.setIsLoagin(true);

  const user = await myProfileStore.fetchMyProfile();
  user && myPostsStore.fetchMyPosts(user.userId);
});

function onPostEdited(newText: string) {
  console.log("new text", newText);
  if (newText.length === 0) {
    removePost(editingPostId.value!);
    return;
  }

  myPostsStore.editPost(editingPostId.value!, newText);
  editingPostId.value = null;
}

const isModalOpen = ref(false);

function openModal() {
  isModalOpen.value = true;
}

function closeModal() {
  isModalOpen.value = false;
}
</script>

<template>
  <MainLayout>
    <Loader v-if="!posts || !profile" />
    <template v-else>
      <div class="wallpaper-block">
        <img :src="wallpaperMock" alt="wallpaper of profile" class="wallpaper" />
        <button @click="openModal">Изменить профиль</button>
      </div>
      <div class="main-info">
        <div class="avatar">
          <img :src="avatarMock" alt="avatar" />
        </div>
        <div class="name-block">
          <span class="name">Ярцев Владимир</span> <br />
          <snan class="username">@vyartssev_</snan>
        </div>
      </div>
      <div class="other-info">
        <p class="description">Информация о пользователе.</p>
        <p class="registration-date">Регистрация: май 2022 г.</p>
        <p class="subscription-info">
          <span class="number">1</span> подписок&nbsp;&nbsp;&nbsp;&nbsp;<span class="number">0</span> подписчиков
        </p>
      </div>
      <div class="feed">
        <h2>
          <p>Ваша лента</p>
          <div class="line"></div>
        </h2>
      </div>
      <div class="posts">
        <Post
          v-for="post of posts"
          :avatar-link="avatarMock"
          :first-name="profile.firstName"
          :last-name="profile.lastName"
          :username="profile.username"
          :date="post.date"
          :text="post.text"
          :context-menu="[
            { label: 'Редактировать', onClick: () => starPostEditing(post.id) },
            { label: 'Удалить', onClick: () => removePost(post.id) },
          ]"
          :edit-mode="post.id === editingPostId"
          @edited="onPostEdited"
          class="post"
        />
      </div>

      <EditProfileModal v-if="isModalOpen" @close="closeModal" />
    </template>
  </MainLayout>
</template>

<style scoped lang="less">
.wallpaper-block {
  position: relative;

  .wallpaper {
    width: 100%;
    object-fit: fill;
    border-radius: 10px;
  }

  button {
    cursor: pointer;
    position: absolute;
    bottom: 15px;
    right: 8px;
    background: #ffffff;
    border: none;
    border-radius: 80px;
    padding: 8px 18px;
    z-index: 100;
    font-size: 15px;
    font-family: "Open Sans", sans-serif;
  }
}

.main-info {
  margin-top: 0;
  margin-left: 20px;
  display: flex;
  flex-direction: row;
  justify-content: flex-start;
  align-items: flex-start;
  .avatar {
    height: 145px;
    width: 145px;

    img {
      width: 95%;
      height: 95%;
      object-fit: fill;
      border: 0.25px solid #727272;
      border-radius: 50%;
      position: relative;
      top: -80px;
    }
  }

  .name-block {
    margin-top: 15px;
    margin-left: 10px;
    .name {
      line-height: 1.2em;
      font-size: 30px;
    }

    .username {
      line-height: 1.2em;
      font-size: 24px;
      color: #848484;
    }
  }
}
.other-info {
  margin-left: 20px;

  .description {
    margin-top: -30px;
    font-weight: 200;
    font-size: 28px;
  }

  .registration-date {
    margin-top: 10px;
    font-weight: 200;
    font-size: 22px;
    color: #848484;
  }

  .subscription-info {
    margin-top: 10px;
    font-weight: 200;
    font-size: 20px;
    color: #848484;

    .number {
      color: #000;
    }
  }
}

.feed {
  display: flex;
  flex-direction: column;
  justify-content: start;
  align-items: center;
  h2 {
    margin-top: 30px;
    display: inline-flex;
    flex-direction: column;
    justify-content: flex-start;
    align-items: center;
    font-weight: 300;
    font-size: 28px;
    line-height: 1em;

    .line {
      margin-top: 3px;
      height: 6px;
      width: 110%;
      background: #ffc700;
      border-radius: 65px;
    }
  }
}

.posts {
  width: 90%;
  margin-top: 30px;

  .post:not(:first-child) {
    margin-top: 70px;
  }
}
</style>
