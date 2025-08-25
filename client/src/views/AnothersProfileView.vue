<script setup lang="ts">
import MainLayout from "../layouts/MainLayout.vue";
import Post from "@/components/Post.vue";
import wallpaperMock from "../assets/wallpaperMock.png";
import avatarMock from "../assets/avatarMock.png";
import { storeToRefs } from "pinia";
import { useMyProfileStore } from "@/stores/myProfile";
import { useOthersProfileDataStore } from "@/stores/othersProfileData";
import { useRoute } from "vue-router";
import { onBeforeMount } from "vue";

const othersProfileDataStore = useOthersProfileDataStore();

const { posts, isLoading, profile } = storeToRefs(othersProfileDataStore);

const userId = useRoute().params.id;

onBeforeMount(async () => {
  othersProfileDataStore.setIsPostsLoagin(true);
  othersProfileDataStore.setIsProfileLoagin(true);
  othersProfileDataStore.fetchData(+userId);
});
</script>

<template>
  <MainLayout>
    <Loader v-if="isLoading" />
    <template v-else>
      <div class="wallpaper-block">
        <img :src="wallpaperMock" alt="wallpaper of profile" class="wallpaper" />
      </div>
      <div class="main-info">
        <div class="avatar">
          <img :src="avatarMock" alt="avatar" />
        </div>
        <div class="name-block">
          <span class="name">{{ profile?.surname }} {{ profile?.name }}</span> <br />
          <snan class="username">@yartssev_</snan>
        </div>
      </div>
      <div class="other-info">
        <p class="description">Информация о пользователе.</p>
        <p class="registration-date">Регистрация: декабрь 2016 г.</p>
        <p class="subscription-info">
          <span class="number">{{ profile?.subscriptionsNumber }}</span> подписок&nbsp;&nbsp;&nbsp;&nbsp;<span class="number">{{
            profile?.subscribersNumber
          }}</span>
          подписчиков
        </p>
      </div>
      <div class="feed">
        <h2>
          <p>Посты пользователя</p>
          <div class="line"></div>
        </h2>
      </div>
      <div class="posts">
        <Post
          class="post"
          v-for="post of posts"
          :key="post.id"
          :avatar-link="avatarMock"
          :first-name="profile?.name"
          :last-name="profile?.surname"
          :username="'@' + profile?.username"
          :date="post.date"
          :text="post.text"
        />
      </div>
    </template>
  </MainLayout>
</template>

<style scoped lang="less">
.wallpaper-block {
  position: relative;

  .wallpaper {
    width: 100%;
    object-fit: fill;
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
      width: 100%;
      height: 100%;
      object-fit: fill;
      border: 0.5px solid #000000;
      border-radius: 50%;
      position: relative;
      top: -72.5px;
    }
  }

  .name-block {
    margin-top: 20px;
    margin-left: 20px;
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
    margin-top: 20px;
    font-weight: 200;
    font-size: 28px;
  }

  .registration-date {
    margin-top: 10px;
    font-weight: 200;
    font-size: 22px;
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
