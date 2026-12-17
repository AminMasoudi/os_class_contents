#include <stdio.h>
#include <pthread.h>

int counter = 0;

void *inc(void *args)
{

    for (int i = 0; i < 1000000; i++)
    {
        counter++;
    }
    return NULL;
}

int main(){
    pthread_t threads[2];
    for(int i = 0; i<2; i++){
        pthread_create(&threads[i], NULL, inc, NULL);
    }
    for(int i = 0; i<2; i++){
        pthread_join(threads[i], NULL);
    }
    printf("COUNTER: %d\n", counter);

    return 0;
    
}