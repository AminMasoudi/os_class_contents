#include <stdio.h>
#include <semaphore.h>
#include <unistd.h>
#include <pthread.h>

sem_t semaphore;

void* task(void* args){
    int id = *(int*)args;
    sem_wait(&semaphore);
    printf("Starting thread-{%d}\n", id);
    sleep(2);
    printf("thread-{%d} Done\n", id);
    sem_post(&semaphore);
}


int main(){
    pthread_t threads[5];
    sem_init(&semaphore, 0, 2);
    int ids[5];
    for(int i = 0; i<5; i++){
        ids[i] = i+1;
        pthread_create(&threads[i], NULL, task, &ids[i]);
    }
    for(int i = 0; i<5; i++){
        pthread_join(threads[i], NULL);
    }
    sem_destroy(&semaphore);

}
