import { BASE_URL } from "@/consts";
import type { ServiceUser } from "./types/User";

export function getUser(userId: number): Promise<User | null> {
  return new Promise((resolve) => {
    fetch(`${BASE_URL}/user/${userId}`, {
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
        resolve(serviceUserToUser(json.data));
      })
      .catch(() => resolve(null));
  });
}

export function getCurrentUser(): Promise<User | null> {
  return new Promise((resolve) => {
    fetch(`${BASE_URL}/user/current`, {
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
        resolve(serviceUserToUser(json.data));
      })
      .catch(() => resolve(null));
  });
}

export function getSubscriptions(userId: number): Promise<User[] | null> {
  return new Promise((resolve) => {
    fetch(`${BASE_URL}/user/${userId}/subscriptions`, {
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
        resolve(json.data.map(serviceUserToUser));
      })
      .catch(() => resolve(null));
  });
}

export function getSubscribers(userId: number): Promise<User[] | null> {
  return new Promise((resolve) => {
    fetch(`${BASE_URL}/user/${userId}/subscribers`, {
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
        resolve(json.data.map(serviceUserToUser));
      })
      .catch(() => resolve(null));
  });
}

export function searchUsers(searchText: string): Promise<User[] | null> {
  return new Promise((resolve) => {
    fetch(`${BASE_URL}/user/${userId}?searchText=${encodeURIComponent(searchText)}`, {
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
        resolve(json.data.map(serviceUserToUser));
      })
      .catch(() => resolve(null));
  });
}

export function serviceUserToUser(serviceUser: ServiceUser): User {
  return {
    ...serviceUser,
    userId: serviceUser.user_id,
    avatarLink: serviceUser.avatar_link,
    subscribersNumber: serviceUser.subscribers_number,
    subscriptionsNumber: serviceUser.subscriptions_number,
  };
}
