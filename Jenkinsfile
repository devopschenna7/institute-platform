pipeline{
    agent any 
    tools {
       nodejs 'node-24'
       go 'go-1.25'
    }
    environment{
        TAG = "${env.BUILD_NUMBER}"
    }
    stages{
        stage("cloning the code"){
            steps{
                git branch: 'main', changelog: false, credentialsId: 'gitHubCreds', poll: false, url: 'https://github.com/devopschenna7/institute-platform.git'
            }
        }
        stage("compile frontend"){
            steps{
                sh """
                   cd frontend 
                   npm ci 
                   npm run build
                """
            }
        }
        stage("compile backend"){
            steps{
                sh """
                   cd backend
                   go build -o app ./cmd/api
                """
            }
        }
        stage("frontend unit test cases"){
            steps{
                sh """
                  cd frontend 
                  npm test -- --run
                """
            }
        }
        stage("Backend unit test cases"){
            steps{
                sh """
                   cd backend 
                   go test ./...
                """
            }
        }
        stage("docker build"){
            parallel{
                stage("frontend image build"){
                    steps{
                        sh "cd frontend && docker build -t devopschenna/frontend:${TAG} ."
                    }
                }
                stage("backend image build"){
                    steps{
                        sh "cd backend && docker build -t devopschenna/backend:${TAG} ."
                    }
                }
            }


        }
    }
}